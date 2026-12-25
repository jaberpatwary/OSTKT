package httpapi

import (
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
)

func (h *Handler) searchEmployees(c *gin.Context) {
	query := c.Query("q")
	if runes := []rune(query); len(runes) > 100 {
		query = string(runes[:100])
	}
	c.JSON(http.StatusOK, gin.H{"matches": h.tickets.SearchEmployees(query, usecase.MaxSearchResults)})
}

func (h *Handler) setTicketStatus(c *gin.Context) {
	var request setTicketStatusRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request"})
		return
	}
	previous, ok := h.ticketForCurrentUser(c)
	if !ok {
		return
	}
	ticket, emailQueued, err := h.tickets.SetStatus(c.Request.Context(), c.Param("id"), request.Status)
	switch err {
	case nil:
		if previous.Status != ticket.Status {
			h.recordWorkActivity(c, "ticket", ticket.ID, "status_changed", fmt.Sprintf("Status changed: %s → %s", previous.Status, ticket.Status))
		}
		if previous.Status != ticket.Status {
			h.notifyTicketEvent(c.Request.Context(), ticket, "status_changed", fmt.Sprintf("%s · Status: %s → %s", ticket.EmployeeName, previous.Status, ticket.Status))
		}
		c.JSON(http.StatusOK, toView(ticket, emailQueued))
	case usecase.ErrInvalidStatus:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case domain.ErrNotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
	default:
		log.Printf("ticket status update failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update ticket status"})
	}
}

func (h *Handler) assignTicket(c *gin.Context) {
	if isAgent(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "only administrators and managers can reassign tickets"})
		return
	}
	var request assignTicketRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request"})
		return
	}
	request.Assignee = strings.TrimSpace(request.Assignee)
	if request.Assignee != "" {
		request.Assignee = resolveAssistantAssigneeFrom(request.Assignee, h.assistantTeamNames(c.Request.Context()))
		if request.Assignee == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "choose an active team member from the list"})
			return
		}
	}
	previous, previousErr := h.tickets.Get(c.Request.Context(), c.Param("id"))
	ticket, err := h.tickets.Assign(c.Request.Context(), c.Param("id"), request.Assignee)
	switch err {
	case nil:
		if previousErr == nil && previous.AssignedTo != ticket.AssignedTo {
			oldAssignee := previous.AssignedTo
			if strings.TrimSpace(oldAssignee) == "" {
				oldAssignee = "Unassigned"
			}
			newAssignee := ticket.AssignedTo
			if strings.TrimSpace(newAssignee) == "" {
				newAssignee = "Unassigned"
			}
			h.recordWorkActivity(c, "ticket", ticket.ID, "assignee_changed", fmt.Sprintf("Assignee changed: %s → %s", oldAssignee, newAssignee))
		}
		if previousErr == nil && previous.AssignedTo != ticket.AssignedTo {
			oldAssignee, newAssignee := strings.TrimSpace(previous.AssignedTo), strings.TrimSpace(ticket.AssignedTo)
			if oldAssignee == "" {
				oldAssignee = "Unassigned"
			}
			if newAssignee == "" {
				newAssignee = "Unassigned"
			}
			h.notifyTicketEvent(c.Request.Context(), ticket, "assigned", fmt.Sprintf("%s · Assigned to: %s (was %s)", ticket.EmployeeName, newAssignee, oldAssignee))
		}
		c.JSON(http.StatusOK, toView(ticket, false))
	case usecase.ErrAssigneeTooLong:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case domain.ErrNotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
	default:
		log.Printf("ticket assignment failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not assign ticket"})
	}
}

func (h *Handler) setTicketPriority(c *gin.Context) {
	var request setTicketPriorityRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request"})
		return
	}
	previous, ok := h.ticketForCurrentUser(c)
	if !ok {
		return
	}
	ticket, err := h.tickets.SetPriority(c.Request.Context(), c.Param("id"), request.Priority)
	switch err {
	case nil:
		if previous.Priority != ticket.Priority {
			h.recordWorkActivity(c, "ticket", ticket.ID, "priority_changed", fmt.Sprintf("Priority changed: %s → %s", previous.Priority, ticket.Priority))
		}
		c.JSON(http.StatusOK, toView(ticket, false))
	case usecase.ErrInvalidPriority:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case usecase.ErrSLAPaused:
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case domain.ErrNotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
	default:
		log.Printf("ticket priority update failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update ticket priority"})
	}
}

func (h *Handler) setTicketSLAPause(c *gin.Context) {
	var request struct {
		Paused bool `json:"paused"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request"})
		return
	}
	previous, ok := h.ticketForCurrentUser(c)
	if !ok {
		return
	}
	ticket, err := h.tickets.SetSLAPaused(c.Request.Context(), c.Param("id"), request.Paused)
	switch err {
	case nil:
		if (previous.SLAPausedAt == nil) != (ticket.SLAPausedAt == nil) {
			message := "SLA timer resumed"
			if ticket.SLAPausedAt != nil {
				message = "SLA timer paused while waiting"
			}
			h.recordWorkActivity(c, "ticket", ticket.ID, "sla_changed", message)
		}
		c.JSON(http.StatusOK, toView(ticket, false))
	case usecase.ErrInvalidStatus:
		c.JSON(http.StatusConflict, gin.H{"error": "completed tickets cannot pause or resume an SLA"})
	case domain.ErrNotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
	default:
		log.Printf("ticket SLA update failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update ticket SLA"})
	}
}

func (h *Handler) createTicket(c *gin.Context) {
	var request createTicketRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request"})
		return
	}
	ticket, emailQueued, err := h.tickets.Create(c.Request.Context(), usecase.CreateTicketInput{
		Name: request.Name, EmployeeID: request.EmployeeID, Status: request.Status,
		Problem: request.Problem, AssetTag: request.AssetTag, CreatedBy: currentCreatorName(c), AssignedTo: request.AssignedTo, Priority: request.Priority,
	})
	if err != nil {
		h.writeCreateError(c, err)
		return
	}
	h.recordWorkActivity(c, "ticket", ticket.ID, "created", "Ticket created for "+ticket.EmployeeName)
	h.notifyTicketEvent(c.Request.Context(), ticket, "created", ticket.EmployeeName+": "+ticket.Problem+" · Assigned to: "+ticket.AssignedTo)
	c.JSON(http.StatusCreated, toView(ticket, emailQueued))
}

func (h *Handler) writeCreateError(c *gin.Context, err error) {
	switch {
	case err == usecase.ErrInvalidStatus:
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be 'pending', 'in_progress', or 'done'"})
	case err == usecase.ErrEmployeeMissing:
		c.JSON(http.StatusBadRequest, gin.H{"error": "employee name is required"})
	case err == usecase.ErrEmployeeUnknown:
		c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
	case err == usecase.ErrProblemRequired, err == usecase.ErrProblemTooLong, err == usecase.ErrAssigneeTooLong, err == usecase.ErrAssetTagTooLong, err == usecase.ErrInvalidPriority:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		if ambiguous, ok := err.(*usecase.AmbiguousEmployeeError); ok {
			c.JSON(http.StatusConflict, gin.H{"error": "multiple employees match", "matches": ambiguous.Matches})
			return
		}
		log.Printf("ticket creation failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save ticket"})
	}
}

func (h *Handler) markDone(c *gin.Context) {
	if _, ok := h.ticketForCurrentUser(c); !ok {
		return
	}
	result, err := h.tickets.Complete(c.Request.Context(), c.Param("id"))
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return
		}
		log.Printf("ticket completion failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update ticket"})
		return
	}
	if result.AlreadyDone {
		c.JSON(http.StatusOK, gin.H{
			"message": "ticket was already completed", "already_done": true,
			"ticket": toView(result.Ticket, false),
		})
		return
	}
	h.recordWorkActivity(c, "ticket", result.Ticket.ID, "status_changed", "Status changed to done")
	h.notifyTicketEvent(c.Request.Context(), result.Ticket, "status_changed", result.Ticket.EmployeeName+" · Status changed to done")
	c.JSON(http.StatusOK, gin.H{
		"message": "ticket completed", "already_done": false,
		"ticket": toView(result.Ticket, result.EmailQueued),
	})
}

func (h *Handler) getTicket(c *gin.Context) {
	ticket, ok := h.ticketForCurrentUser(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, toView(ticket, false))
}

func (h *Handler) listTickets(c *gin.Context) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "100"))
	if err != nil || limit <= 0 || limit > usecase.MaxTicketLimit {
		limit = 100
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 || offset > 1000000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offset must be between 0 and 1,000,000"})
		return
	}
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	var from, until time.Time
	if c.Query("from") != "" || c.Query("until") != "" {
		var parseErr error
		from, parseErr = time.Parse(time.RFC3339, c.Query("from"))
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "from must be an RFC3339 timestamp"})
			return
		}
		until, parseErr = time.Parse(time.RFC3339, c.Query("until"))
		if parseErr != nil || !until.After(from) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "until must be after from"})
			return
		}
	}
	tickets, total, err := h.pageTicketsForCurrentUser(c, status, from, until, c.Query("q"), limit, offset)
	if err != nil {
		if err == usecase.ErrInvalidFilter {
			c.JSON(http.StatusBadRequest, gin.H{"error": "status must be 'pending', 'in_progress', or 'done'"})
			return
		}
		log.Printf("ticket list failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load tickets"})
		return
	}
	views := make([]ticketView, 0, len(tickets))
	for _, ticket := range tickets {
		views = append(views, toView(ticket, false))
	}
	c.JSON(http.StatusOK, gin.H{"tickets": views, "count": len(views), "total": total, "limit": limit, "offset": offset})
}

func (h *Handler) exportTicketsCSV(c *gin.Context) {
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	var from, until time.Time
	if c.Query("from") != "" || c.Query("until") != "" {
		var err error
		from, err = time.Parse(time.RFC3339, c.Query("from"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "from must be an RFC3339 timestamp"})
			return
		}
		until, err = time.Parse(time.RFC3339, c.Query("until"))
		if err != nil || !until.After(from) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "until must be after from"})
			return
		}
	}
	tickets, total, err := h.pageTicketsForCurrentUser(c, status, from, until, c.Query("q"), MaxCSVExportRows, 0)
	if errors.Is(err, usecase.ErrInvalidFilter) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be pending, in_progress, or done"})
		return
	}
	if err != nil {
		log.Printf("ticket CSV export failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not export tickets"})
		return
	}
	if total > MaxCSVExportRows {
		c.JSON(http.StatusConflict, gin.H{"error": "More than 10,000 tickets match. Narrow the date or status filter and export again."})
		return
	}
	if len(tickets) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No tickets match the current filters."})
		return
	}
	rows := make([][]string, 0, len(tickets))
	for _, ticket := range tickets {
		rows = append(rows, []string{
			strconv.FormatUint(uint64(ticket.ID), 10), ticket.TicketNumber, ticket.EmployeeName,
			ticket.EmployeeID, ticket.Department, ticket.Problem, ticket.AssetTag, ticket.CreatedBy, ticket.AssignedTo,
			ticket.Priority, ticket.SLADueAt.UTC().Format(time.RFC3339), ticket.Status,
			ticket.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	filename := "tickets-" + time.Now().UTC().Format("20060102-150405") + ".csv"
	writeCSVResponse(c, filename, []string{"ID", "Ticket number", "Employee", "Employee ID", "Department", "Problem", "Asset tag", "Created by", "Assigned to", "Priority", "SLA due (UTC)", "Status", "Created at (UTC)"}, rows)
}
