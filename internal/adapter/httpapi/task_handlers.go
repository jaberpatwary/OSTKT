package httpapi

import (
	"encoding/csv"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"strconv"
	"strings"
	"ticket-system/internal/domain"
	"ticket-system/internal/usecase"
	"time"
	"unicode"
)

func (h *Handler) listTasks(c *gin.Context) {
	if h.tasks == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "task service is unavailable"})
		return
	}
	createdFrom, createdUntil, ok := parseTaskDateRange(c)
	if !ok {
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "100"))
	if err != nil || limit <= 0 || limit > usecase.MaxTaskLimit {
		limit = 100
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 || offset > 1000000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offset must be between 0 and 1,000,000"})
		return
	}
	filter := domain.TaskFilter{
		Status: c.Query("status"), Assignee: c.Query("assignee"), Query: c.Query("q"),
		CreatedFrom: createdFrom, CreatedUntil: createdUntil, Limit: limit, Offset: offset,
	}
	if isAgent(c) {
		filter.Assignee = ""
		filter.Assignees = agentAssigneeNames(c)
	}
	tasks, total, err := h.tasks.List(c.Request.Context(), filter)
	if err != nil {
		if err == usecase.ErrTaskInvalidStatus {
			c.JSON(http.StatusBadRequest, gin.H{"error": "status must be pending, in_progress, or done"})
			return
		}
		log.Printf("task list failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load tasks"})
		return
	}
	views := make([]taskView, 0, len(tasks))
	for _, task := range tasks {
		views = append(views, toTaskView(task))
	}
	c.JSON(http.StatusOK, gin.H{"tasks": views, "count": len(views), "total": total, "limit": limit, "offset": offset})
}

func parseTaskDateRange(c *gin.Context) (time.Time, time.Time, bool) {
	fromValue, untilValue := strings.TrimSpace(c.Query("from")), strings.TrimSpace(c.Query("until"))
	if fromValue == "" && untilValue == "" {
		return time.Time{}, time.Time{}, true
	}
	from, err := time.Parse(time.RFC3339, fromValue)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "from must be an RFC3339 timestamp"})
		return time.Time{}, time.Time{}, false
	}
	until, err := time.Parse(time.RFC3339, untilValue)
	if err != nil || !until.After(from) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "until must be after from"})
		return time.Time{}, time.Time{}, false
	}
	return from, until, true
}

func taskCreatedAtInRange(createdAt, from, until time.Time) bool {
	return (from.IsZero() || !createdAt.Before(from)) && (until.IsZero() || createdAt.Before(until))
}

func (h *Handler) exportTasksCSV(c *gin.Context) {
	if h.tasks == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "task service is unavailable"})
		return
	}
	createdFrom, createdUntil, ok := parseTaskDateRange(c)
	if !ok {
		return
	}
	query := strings.TrimSpace(c.Query("q"))
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	assignee := strings.TrimSpace(c.Query("assignee"))
	var allowedAssignees []string
	if isAgent(c) {
		assignee = ""
		allowedAssignees = agentAssigneeNames(c)
	}
	var tasks []domain.Task
	var total int64
	var err error
	if strings.HasPrefix(strings.ToLower(query), "tsk-") {
		idValue, parseErr := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(query), "tsk-"), 10, 64)
		getter, ok := h.tasks.(taskGetter)
		if parseErr == nil && idValue > 0 && ok {
			if status != "" && status != domain.StatusPending && status != domain.StatusInProgress && status != domain.StatusDone {
				c.JSON(http.StatusBadRequest, gin.H{"error": "status must be pending, in_progress, or done"})
				return
			}
			task, getErr := getter.Get(c.Request.Context(), uint(idValue))
			if getErr != nil && !errors.Is(getErr, domain.ErrNotFound) {
				log.Printf("task CSV export lookup failed: %v", getErr)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "could not export tasks"})
				return
			}
			if getErr == nil && agentOwns(c, task.AssignedTo) && (status == "" || status == task.Status) && (assignee == "" || assignee == task.AssignedTo) && taskCreatedAtInRange(task.CreatedAt, createdFrom, createdUntil) {
				tasks = []domain.Task{task}
				total = 1
			}
		} else {
			tasks, total, err = h.tasks.List(c.Request.Context(), domain.TaskFilter{
				Status: status, Assignee: assignee, Assignees: allowedAssignees, Query: query,
				CreatedFrom: createdFrom, CreatedUntil: createdUntil, Limit: MaxCSVExportRows,
			})
		}
	} else {
		tasks, total, err = h.tasks.List(c.Request.Context(), domain.TaskFilter{
			Status: status, Assignee: assignee, Assignees: allowedAssignees, Query: query,
			CreatedFrom: createdFrom, CreatedUntil: createdUntil, Limit: MaxCSVExportRows,
		})
	}
	if errors.Is(err, usecase.ErrTaskInvalidStatus) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be pending, in_progress, or done"})
		return
	}
	if err != nil {
		log.Printf("task CSV export failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not export tasks"})
		return
	}
	if total > MaxCSVExportRows {
		c.JSON(http.StatusConflict, gin.H{"error": "More than 10,000 tasks match. Narrow the status or search filter and export again."})
		return
	}
	if len(tasks) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No tasks match the current filters."})
		return
	}
	rows := make([][]string, 0, len(tasks))
	for _, task := range tasks {
		rows = append(rows, []string{
			strconv.FormatUint(uint64(task.ID), 10), task.Title, task.Description,
			task.CreatedBy, task.AssignedTo, task.Priority, task.DueDate,
			task.Status, task.CreatedAt.UTC().Format(time.RFC3339), task.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	filename := "tasks-" + time.Now().UTC().Format("20060102-150405") + ".csv"
	writeCSVResponse(c, filename, []string{"ID", "Title", "Details", "Given by", "Assigned to", "Priority", "Due date", "Status", "Created at (UTC)", "Updated at (UTC)"}, rows)
}

func writeCSVResponse(c *gin.Context, filename string, headers []string, rows [][]string) {
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.Status(http.StatusOK)
	if _, err := c.Writer.Write([]byte{0xef, 0xbb, 0xbf}); err != nil {
		log.Printf("CSV response interrupted before rows were written")
		return
	}
	writer := csv.NewWriter(c.Writer)
	if err := writer.Write(csvSafeRow(headers)); err != nil {
		log.Printf("CSV header write failed: %v", err)
		return
	}
	for _, row := range rows {
		if err := writer.Write(csvSafeRow(row)); err != nil {
			log.Printf("CSV row write failed: %v", err)
			return
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		log.Printf("CSV response failed: %v", err)
	}
}

func csvSafeRow(row []string) []string {
	safe := make([]string, len(row))
	for i, value := range row {
		trimmed := strings.TrimLeftFunc(value, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) })
		if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
			value = "'" + value
		}
		safe[i] = value
	}
	return safe
}

func (h *Handler) createTask(c *gin.Context) {
	if h.tasks == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "task service is unavailable"})
		return
	}
	var request createTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task request"})
		return
	}
	assignee := strings.TrimSpace(request.AssignedTo)
	if assignee != "" && !strings.EqualFold(assignee, usecase.DefaultTaskAssignee) {
		assignee = resolveAssistantAssigneeFrom(assignee, h.assistantTeamNames(c.Request.Context()))
		if assignee == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "choose an active team member from the list"})
			return
		}
	} else {
		assignee = ""
	}
	task, err := h.tasks.Create(c.Request.Context(), usecase.CreateTaskInput{
		Title: request.Title, Description: request.Description, CreatedBy: currentCreatorName(c), AssignedTo: assignee,
		Priority: request.Priority, DueDate: request.DueDate,
	})
	if err != nil {
		writeTaskError(c, err)
		return
	}
	h.recordWorkActivity(c, "task", task.ID, "created", "Task created: "+task.Title)
	h.notifyTaskEvent(c.Request.Context(), task, "created", task.Title+" · Given by: "+task.CreatedBy+" · Assigned to: "+task.AssignedTo)
	c.JSON(http.StatusCreated, gin.H{"task": toTaskView(task)})
}

func (h *Handler) updateTask(c *gin.Context) {
	if h.tasks == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "task service is unavailable"})
		return
	}
	idValue, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || idValue == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}
	var request updateTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task update"})
		return
	}
	var previous domain.Task
	if getter, ok := h.tasks.(taskGetter); ok {
		previous, _ = getter.Get(c.Request.Context(), uint(idValue))
	}
	if isAgent(c) {
		if previous.ID == 0 || !agentOwns(c, previous.AssignedTo) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		if request.AssignedTo != nil && !agentOwns(c, *request.AssignedTo) {
			c.JSON(http.StatusForbidden, gin.H{"error": "agents cannot reassign tasks"})
			return
		}
	}
	if request.AssignedTo != nil && strings.TrimSpace(*request.AssignedTo) != "" {
		requested := strings.TrimSpace(*request.AssignedTo)
		resolved := ""
		if strings.EqualFold(requested, usecase.DefaultTaskAssignee) {
			resolved = usecase.DefaultTaskAssignee
		} else if previous.ID > 0 && requested == previous.AssignedTo {
			resolved = previous.AssignedTo // Preserve unchanged historical owners without allowing new inactive assignments.
		} else {
			resolved = resolveAssistantAssigneeFrom(requested, h.assistantTeamNames(c.Request.Context()))
		}
		if resolved == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "choose an active team member from the list or Unassigned"})
			return
		}
		request.AssignedTo = &resolved
	}
	// Keep task creator attribution immutable after creation; edits should not
	// rewrite which signed-in account originally created the task.
	request.CreatedBy = nil
	task, err := h.tasks.Update(c.Request.Context(), uint(idValue), usecase.UpdateTaskInput{
		Title: request.Title, Description: request.Description, CreatedBy: request.CreatedBy, AssignedTo: request.AssignedTo,
		Priority: request.Priority, DueDate: request.DueDate, Status: request.Status,
	})
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		writeTaskError(c, err)
		return
	}
	if previous.ID == 0 {
		h.recordWorkActivity(c, "task", task.ID, "updated", "Task was updated")
	} else {
		if previous.Status != task.Status {
			h.recordWorkActivity(c, "task", task.ID, "status_changed", fmt.Sprintf("Status changed: %s → %s", previous.Status, task.Status))
			h.notifyTaskEvent(c.Request.Context(), task, "status_changed", fmt.Sprintf("%s · Status: %s → %s", task.Title, previous.Status, task.Status))
		}
		if previous.AssignedTo != task.AssignedTo {
			oldAssignee, newAssignee := previous.AssignedTo, task.AssignedTo
			if strings.TrimSpace(oldAssignee) == "" {
				oldAssignee = usecase.DefaultTaskAssignee
			}
			if strings.TrimSpace(newAssignee) == "" {
				newAssignee = usecase.DefaultTaskAssignee
			}
			h.recordWorkActivity(c, "task", task.ID, "assignee_changed", fmt.Sprintf("Assignee changed: %s → %s", oldAssignee, newAssignee))
			h.notifyTaskEvent(c.Request.Context(), task, "assigned", fmt.Sprintf("%s · Assigned to: %s (was %s)", task.Title, newAssignee, oldAssignee))
		}
		if previous.Priority != task.Priority {
			h.recordWorkActivity(c, "task", task.ID, "priority_changed", fmt.Sprintf("Priority changed: %s → %s", previous.Priority, task.Priority))
		}
		if previous.DueDate != task.DueDate {
			oldDue, newDue := previous.DueDate, task.DueDate
			if oldDue == "" {
				oldDue = "No due date"
			}
			if newDue == "" {
				newDue = "No due date"
			}
			h.recordWorkActivity(c, "task", task.ID, "updated", fmt.Sprintf("Due date changed: %s → %s", oldDue, newDue))
		}
		if previous.Title != task.Title || previous.Description != task.Description || previous.CreatedBy != task.CreatedBy {
			h.recordWorkActivity(c, "task", task.ID, "updated", "Task details or Given by were updated")
		}
	}
	c.JSON(http.StatusOK, gin.H{"task": toTaskView(task)})
}

func writeTaskError(c *gin.Context, err error) {
	switch err {
	case usecase.ErrTaskTitleRequired, usecase.ErrTaskTitleTooLong, usecase.ErrTaskDescriptionTooLong,
		usecase.ErrTaskCreatorRequired, usecase.ErrTaskCreatorTooLong,
		usecase.ErrTaskAssigneeTooLong, usecase.ErrTaskInvalidPriority, usecase.ErrTaskInvalidStatus,
		usecase.ErrTaskInvalidDueDate, usecase.ErrTaskNoChanges:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("task save failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save task"})
	}
}
