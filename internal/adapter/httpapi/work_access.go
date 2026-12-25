package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"ticket-system/internal/domain"
)

type filteredTicketPager interface {
	PageFiltered(context.Context, domain.TicketFilter) ([]domain.Ticket, int64, error)
}

func authenticatedRole(c *gin.Context) string {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(user.Role))
}

func isAgent(c *gin.Context) bool { return authenticatedRole(c) == "agent" }

func isAdminOrManager(c *gin.Context) bool {
	role := authenticatedRole(c)
	return role == "admin" || role == "manager"
}

func agentAssigneeNames(c *gin.Context) []string {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		return nil
	}
	seen := make(map[string]struct{}, 2)
	names := make([]string, 0, 2)
	for _, value := range []string{user.DisplayName, user.Username} {
		value = strings.TrimSpace(value)
		key := strings.ToLower(value)
		if value == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		names = append(names, value)
	}
	return names
}

func agentOwns(c *gin.Context, assignedTo string) bool {
	if !isAgent(c) {
		return true
	}
	assignedTo = strings.ToLower(strings.TrimSpace(assignedTo))
	if assignedTo == "" {
		return false
	}
	for _, candidate := range agentAssigneeNames(c) {
		if assignedTo == strings.ToLower(strings.TrimSpace(candidate)) {
			return true
		}
	}
	return false
}

func (h *Handler) ticketForCurrentUser(c *gin.Context) (domain.Ticket, bool) {
	ticket, err := h.tickets.Get(c.Request.Context(), c.Param("id"))
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return domain.Ticket{}, false
	}
	if err != nil {
		log.Printf("ticket access check failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load ticket"})
		return domain.Ticket{}, false
	}
	if !agentOwns(c, ticket.AssignedTo) {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return domain.Ticket{}, false
	}
	return ticket, true
}

func (h *Handler) taskForCurrentUser(c *gin.Context, id uint) (domain.Task, bool) {
	getter, ok := h.tasks.(taskGetter)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "task lookup is unavailable"})
		return domain.Task{}, false
	}
	task, err := getter.Get(c.Request.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return domain.Task{}, false
	}
	if err != nil {
		log.Printf("task access check failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load task"})
		return domain.Task{}, false
	}
	if !agentOwns(c, task.AssignedTo) {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return domain.Task{}, false
	}
	return task, true
}

func (h *Handler) pageTicketsForCurrentUser(c *gin.Context, status string, from, until time.Time, query string, limit, offset int) ([]domain.Ticket, int64, error) {
	if !isAgent(c) {
		return h.tickets.Page(c.Request.Context(), status, from, until, query, limit, offset)
	}
	pager, ok := h.tickets.(filteredTicketPager)
	if !ok {
		return nil, 0, errors.New("agent ticket filtering is unavailable")
	}
	return pager.PageFiltered(c.Request.Context(), domain.TicketFilter{
		Status: status, CreatedFrom: from, CreatedUntil: until, Query: query,
		Assignees: agentAssigneeNames(c), Limit: limit, Offset: offset,
	})
}
