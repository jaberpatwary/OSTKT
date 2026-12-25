package httpapi

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"ticket-system/internal/domain"
	"ticket-system/internal/usecase"
	"time"
)

func (h *Handler) listNotifications(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	unreadOnly, _ := strconv.ParseBool(c.Query("unread_only"))
	items, unreadCount, err := h.notifications.List(c.Request.Context(), user.ID, unreadOnly, limit)
	if err != nil {
		log.Printf("notification list failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load notifications"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"notifications": items, "unread_count": unreadCount})
}

func (h *Handler) markNotificationRead(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	parsedID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || parsedID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid notification ID"})
		return
	}
	updated, err := h.notifications.MarkRead(c.Request.Context(), user.ID, uint(parsedID))
	if err != nil {
		log.Printf("notification mark-read failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update notification"})
		return
	}
	if !updated {
		c.JSON(http.StatusNotFound, gin.H{"error": "notification not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"read": true})
}

func (h *Handler) markAllNotificationsRead(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	if err := h.notifications.MarkAllRead(c.Request.Context(), user.ID); err != nil {
		log.Printf("mark all notifications read failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update notifications"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"read": true})
}

func (h *Handler) confirmLaptopIssueReceipt(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	issueID, ok := parsePathID(c)
	if !ok {
		return
	}
	var request struct {
		ReceiverName string `json:"receiver_name"`
		Note         string `json:"note"`
	}
	if !bindPlatformJSON(c, &request) {
		return
	}
	if strings.TrimSpace(request.ReceiverName) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "select the IT team member who received the laptop"})
		return
	}
	if len([]rune(request.Note)) > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "receipt note must be 1000 characters or fewer"})
		return
	}
	confirmed, err := h.notifications.ConfirmLaptopIssueReceipt(c.Request.Context(), user.ID, issueID, request.ReceiverName, request.Note)
	if err != nil {
		log.Printf("laptop receipt confirmation failed for issue %d by user %d: %v", issueID, user.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not accept this laptop"})
		return
	}
	if !confirmed {
		c.JSON(http.StatusNotFound, gin.H{"error": "the employee name did not match this loan, or this account cannot confirm it"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"received": true})
}

func (h *Handler) listITTeam(c *gin.Context) {
	if h.security == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "IT team directory is unavailable"})
		return
	}
	users, err := h.security.ListUsers(c.Request.Context())
	if err != nil {
		log.Printf("IT team directory read failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load the IT team directory"})
		return
	}
	query := strings.ToLower(strings.TrimSpace(c.Query("q")))
	matches := make([]gin.H, 0, len(users))
	for _, member := range users {
		if !member.Active || member.Role != "admin" && member.Role != "manager" && member.Role != "agent" {
			continue
		}
		name := strings.TrimSpace(member.DisplayName)
		if name == "" {
			name = member.Username
		}
		if query != "" && !strings.Contains(strings.ToLower(name), query) && !strings.Contains(strings.ToLower(member.Username), query) {
			continue
		}
		matches = append(matches, gin.H{"Name": name, "EmployeeID": member.Username, "Department": strings.ToUpper(member.Role)})
	}
	c.JSON(http.StatusOK, gin.H{"matches": matches})
}

func (h *Handler) resolveWorkID(c *gin.Context) (uint, bool) {
	workType := strings.ToLower(strings.TrimSpace(c.Param("type")))
	key := strings.TrimSpace(c.Param("id"))
	switch workType {
	case "ticket":
		ticket, err := h.tickets.Get(c.Request.Context(), key)
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return 0, false
		}
		if err != nil {
			log.Printf("ticket activity lookup failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not find ticket"})
			return 0, false
		}
		if !agentOwns(c, ticket.AssignedTo) {
			c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return 0, false
		}
		return ticket.ID, true
	case "task":
		id, err := strconv.ParseUint(key, 10, 64)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
			return 0, false
		}
		getter, ok := h.tasks.(taskGetter)
		if !ok {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "task lookup is unavailable"})
			return 0, false
		}
		task, err := getter.Get(c.Request.Context(), uint(id))
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return 0, false
		} else if err != nil {
			log.Printf("task activity lookup failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not find task"})
			return 0, false
		}
		if !agentOwns(c, task.AssignedTo) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return 0, false
		}
		return uint(id), true
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "work type must be ticket or task"})
		return 0, false
	}
}

func (h *Handler) listWorkActivity(c *gin.Context) {
	workID, ok := h.resolveWorkID(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	activities, err := h.activities.List(c.Request.Context(), c.Param("type"), workID, limit)
	if err != nil {
		log.Printf("work activity list failed for %s:%d", c.Param("type"), workID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load work history"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"activities": activities})
}

func (h *Handler) createWorkComment(c *gin.Context) {
	workID, ok := h.resolveWorkID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<10)
	var request workCommentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "comment must be valid JSON and under 10 KB"})
		return
	}
	if _, ok := currentAuthenticatedUser(c); !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	actor, _ := currentAuthenticatedUser(c)
	activity, err := h.activities.Record(c.Request.Context(), actor, c.Param("type"), workID, "comment", request.Message)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidActivity) || errors.Is(err, usecase.ErrInvalidWorkType) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "comment must contain 1 to 2,000 characters"})
			return
		}
		log.Printf("work comment save failed for %s:%d", c.Param("type"), workID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save comment"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"activity": activity})
}

func (h *Handler) recordWorkActivity(c *gin.Context, workType string, workID uint, kind, message string) {
	if h.activities == nil || workID == 0 {
		return
	}
	actor, ok := currentAuthenticatedUser(c)
	if !ok {
		return
	}
	if _, err := h.activities.Record(c.Request.Context(), actor, workType, workID, kind, message); err != nil {
		log.Printf("could not record %s activity for %s:%d", kind, workType, workID)
	}
}

func (h *Handler) notifyTaskEvent(ctx context.Context, task domain.Task, event, detail string) {
	notifier, ok := h.notifications.(TaskEventNotifier)
	if !ok {
		return
	}
	if err := notifier.NotifyTaskEvent(ctx, task, event, detail); err != nil {
		log.Printf("could not create task notification for task %d event %s: %v", task.ID, event, err)
	}
}

func (h *Handler) notifyTicketEvent(ctx context.Context, ticket domain.Ticket, event, detail string) {
	notifier, ok := h.notifications.(TicketEventNotifier)
	if !ok {
		return
	}
	if err := notifier.NotifyTicketEvent(ctx, ticket, event, detail); err != nil {
		log.Printf("could not create ticket notification for ticket %d event %s: %v", ticket.ID, event, err)
	}
}

func (h *Handler) listWorkAttachments(c *gin.Context) {
	workID, ok := h.resolveWorkID(c)
	if !ok {
		return
	}
	attachments, err := h.attachments.List(c.Request.Context(), strings.ToLower(c.Param("type")), workID)
	if err != nil {
		log.Printf("attachment list failed for %s:%d", c.Param("type"), workID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load attachments"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"attachments": attachments})
}

func (h *Handler) uploadWorkAttachment(c *gin.Context) {
	workID, ok := h.resolveWorkID(c)
	if !ok {
		return
	}
	const maxRequestBytes = usecase.MaxAttachmentBytes + (1 << 20)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBytes)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if c.Request.MultipartForm != nil {
			defer c.Request.MultipartForm.RemoveAll()
		}
		if errors.As(err, &tooLarge) || errors.Is(err, multipart.ErrMessageTooLarge) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file exceeds the 10 MB limit"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "choose a file to upload"})
		return
	}
	defer file.Close()
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	actor, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	workType := strings.ToLower(c.Param("type"))
	attachment, err := h.attachments.Upload(c.Request.Context(), actor, workType, workID, header.Filename, file)
	if err != nil {
		if errors.Is(err, usecase.ErrAttachmentTooLarge) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file exceeds the 10 MB limit"})
			return
		}
		if errors.Is(err, usecase.ErrInvalidAttachment) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "use a valid PDF, image, TXT, or CSV file (maximum 10 MB)"})
			return
		}
		log.Printf("attachment upload failed for %s:%d", workType, workID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save attachment"})
		return
	}
	h.recordWorkActivity(c, workType, workID, "attachment_added", "Attachment uploaded: "+attachment.OriginalName)
	c.JSON(http.StatusCreated, gin.H{"attachment": attachment})
}

func (h *Handler) downloadWorkAttachment(c *gin.Context) {
	workID, ok := h.resolveWorkID(c)
	if !ok {
		return
	}
	parsedID, err := strconv.ParseUint(c.Param("attachmentID"), 10, 64)
	if err != nil || parsedID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attachment ID"})
		return
	}
	attachment, file, err := h.attachments.Download(c.Request.Context(), strings.ToLower(c.Param("type")), workID, uint(parsedID))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "attachment not found"})
			return
		}
		log.Printf("attachment download failed for %s:%d attachment:%d", c.Param("type"), workID, parsedID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not download attachment"})
		return
	}
	defer file.Close()
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": attachment.OriginalName})
	c.Header("Content-Type", attachment.ContentType)
	c.Header("Content-Disposition", disposition)
	c.Header("Content-Length", strconv.FormatInt(attachment.Size, 10))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, file); err != nil {
		log.Printf("attachment response interrupted for %s:%d attachment:%d", c.Param("type"), workID, parsedID)
	}
}

func writeSecurityError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrInvalidUser), errors.Is(err, usecase.ErrWeakPassword), errors.Is(err, usecase.ErrProductionPasswordPolicy), errors.Is(err, usecase.ErrPasswordTooLong):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrUsernameTaken):
		c.JSON(http.StatusConflict, gin.H{"error": "username is already in use"})
	case errors.Is(err, usecase.ErrLastAdmin):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
	default:
		log.Printf("user management failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save user changes"})
	}
}

func currentAuthenticatedUser(c *gin.Context) (domain.User, bool) {
	value, ok := c.Get(authenticatedUserKey)
	user, valid := value.(domain.User)
	return user, ok && valid
}

func currentCreatorName(c *gin.Context) string {
	if user, ok := currentAuthenticatedUser(c); ok {
		if displayName := strings.TrimSpace(user.DisplayName); displayName != "" {
			return displayName
		}
		if username := strings.TrimSpace(user.Username); username != "" {
			return username
		}
	}
	if username, _, ok := c.Request.BasicAuth(); ok && strings.TrimSpace(username) != "" {
		return strings.TrimSpace(username)
	}
	return "Anonymous user"
}

func (h *Handler) auditWrites() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method != http.MethodPost && method != http.MethodPut && method != http.MethodPatch && method != http.MethodDelete {
			c.Next()
			return
		}
		c.Next()
		user, ok := currentAuthenticatedUser(c)
		if !ok {
			return
		}
		resource := c.Request.URL.Path
		if len(resource) > 240 {
			resource = resource[:240]
		}
		userAgent := c.Request.UserAgent()
		if len(userAgent) > 256 {
			userAgent = userAgent[:256]
		}
		event := domain.AuditEvent{
			UserID: user.ID, Username: user.Username, Role: user.Role,
			Action: method, Resource: resource, StatusCode: c.Writer.Status(),
			IPAddress: c.ClientIP(), UserAgent: userAgent, CreatedAt: time.Now().UTC(),
		}
		if err := h.security.RecordAudit(c.Request.Context(), event); err != nil {
			log.Printf("could not record audit event for %s %s", method, resource)
		}
	}
}
