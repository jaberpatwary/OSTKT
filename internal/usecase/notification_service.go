package usecase

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode"

	"ticket-system/internal/domain"
)

const (
	ticketSLANoticeWindow = 4 * time.Hour
	taskNoticeWindow      = 24 * time.Hour
	attentionListLimit    = 500
)

type TicketNotificationSource interface {
	List(ctx context.Context, status string, from, until time.Time, limit int) ([]domain.Ticket, int64, error)
}

type TaskNotificationSource interface {
	List(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, int64, error)
}

type UserNotificationSource interface {
	ListUsers(ctx context.Context) ([]domain.User, error)
}

type NotificationService struct {
	tickets    TicketNotificationSource
	tasks      TaskNotificationSource
	users      UserNotificationSource
	repository domain.NotificationRepository
	location   *time.Location
	clock      func() time.Time
}

func NewNotificationService(tickets TicketNotificationSource, tasks TaskNotificationSource, users UserNotificationSource, repository domain.NotificationRepository, location *time.Location) *NotificationService {
	if location == nil {
		location = time.UTC
	}
	return &NotificationService{
		tickets: tickets, tasks: tasks, users: users, repository: repository,
		location: location, clock: time.Now,
	}
}

func (s *NotificationService) Run(ctx context.Context, interval time.Duration) {
	if interval < time.Minute {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	if err := s.Scan(ctx); err != nil {
		log.Printf("notification scan failed: %v", err)
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.Scan(ctx); err != nil {
				log.Printf("notification scan failed: %v", err)
			}
		}
	}
}

func (s *NotificationService) Scan(ctx context.Context) error {
	users, err := s.users.ListUsers(ctx)
	if err != nil {
		return err
	}
	activeUsers := make([]domain.User, 0, len(users))
	for _, user := range users {
		if user.Active {
			activeUsers = append(activeUsers, user)
		}
	}
	if len(activeUsers) == 0 {
		return nil
	}
	now := s.clock().UTC()
	tickets, _, err := s.tickets.List(ctx, "", time.Time{}, time.Time{}, attentionListLimit)
	if err != nil {
		return err
	}
	for _, ticket := range tickets {
		if strings.EqualFold(strings.TrimSpace(ticket.Status), domain.StatusDone) || ticket.SLAPausedAt != nil {
			continue
		}
		dueAt := ticket.SLADueAt
		if dueAt.IsZero() && !ticket.CreatedAt.IsZero() {
			dueAt = ticket.CreatedAt.Add(24 * time.Hour)
		}
		if dueAt.IsZero() {
			continue
		}
		attention, severity := attentionKind(now, dueAt, ticketSLANoticeWindow)
		if attention == "" {
			continue
		}
		kind := "ticket_" + attention
		title := "SLA due soon · " + ticket.TicketNumber
		if attention == "overdue" {
			title, severity = "SLA overdue · "+ticket.TicketNumber, "urgent"
		}
		message := strings.TrimSpace(ticket.EmployeeName + ": " + ticket.Problem)
		if len([]rune(message)) > 1800 {
			message = string([]rune(message)[:1800])
		}
		input := domain.NotificationInput{
			EventKey: fmt.Sprintf("ticket:%d:%s:%d", ticket.ID, kind, dueAt.Unix()),
			Kind:     kind, Severity: severity, Title: title, Message: message, Link: "/admin",
		}
		if err := s.repository.CreateForUsers(ctx, notificationRecipients(activeUsers, ticket.AssignedTo), input); err != nil {
			return err
		}
	}
	tasks, _, err := s.tasks.List(ctx, domain.TaskFilter{Limit: attentionListLimit})
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if strings.EqualFold(strings.TrimSpace(task.Status), domain.StatusDone) || strings.TrimSpace(task.DueDate) == "" {
			continue
		}
		day, err := time.ParseInLocation("2006-01-02", task.DueDate, s.location)
		if err != nil {
			continue
		}
		dueAt := day.Add(24*time.Hour - time.Nanosecond).UTC()
		attention, severity := attentionKind(now, dueAt, taskNoticeWindow)
		if attention == "" {
			continue
		}
		kind := "task_" + attention
		title := fmt.Sprintf("Task due soon · TSK-%06d", task.ID)
		if attention == "overdue" {
			title, severity = fmt.Sprintf("Task overdue · TSK-%06d", task.ID), "urgent"
		}
		message := strings.TrimSpace(task.Title)
		if task.Description != "" {
			message += ": " + strings.TrimSpace(task.Description)
		}
		if len([]rune(message)) > 1800 {
			message = string([]rune(message)[:1800])
		}
		input := domain.NotificationInput{
			EventKey: fmt.Sprintf("task:%d:%s:%s", task.ID, kind, task.DueDate),
			Kind:     kind, Severity: severity, Title: title, Message: message, Link: "/?view=tasks",
		}
		if err := s.repository.CreateForUsers(ctx, notificationRecipients(activeUsers, task.AssignedTo), input); err != nil {
			return err
		}
	}
	return nil
}

// NotifyTaskEvent creates an immediate, deduplicated notification for task
// creation, assignment, and status changes. Due-date reminders are generated
// separately by Scan.
func (s *NotificationService) NotifyTaskEvent(ctx context.Context, task domain.Task, event, detail string) error {
	if s.users == nil || s.repository == nil || task.ID == 0 {
		return nil
	}
	var label string
	switch event {
	case "created":
		label = "created"
	case "assigned":
		label = "assignment changed"
	case "status_changed":
		label = "status changed"
	default:
		return nil
	}
	users, err := s.users.ListUsers(ctx)
	if err != nil {
		return err
	}
	activeUsers := make([]domain.User, 0, len(users))
	for _, user := range users {
		if user.Active {
			activeUsers = append(activeUsers, user)
		}
	}
	recipients := taskNotificationRecipients(activeUsers, task)
	if len(recipients) == 0 {
		return nil
	}
	version := task.UpdatedAt
	if event == "created" || version.IsZero() {
		version = task.CreatedAt
	}
	if version.IsZero() {
		version = s.clock()
	}
	detail = strings.TrimSpace(detail)
	if detail == "" {
		detail = strings.TrimSpace(task.Title)
	}
	if len([]rune(detail)) > 1800 {
		detail = string([]rune(detail)[:1800])
	}
	input := domain.NotificationInput{
		EventKey: fmt.Sprintf("task:%d:event:%s:%s", task.ID, event, version.UTC().Format(time.RFC3339Nano)),
		Kind:     "task_" + event,
		Severity: "info",
		Title:    fmt.Sprintf("Task %s · TSK-%06d", label, task.ID),
		Message:  detail,
		Link:     fmt.Sprintf("/admin/tasks?q=TSK-%06d", task.ID),
	}
	return s.repository.CreateForUsers(ctx, recipients, input)
}

// NotifyTicketEvent sends ticket alerts only to the active user assigned to it.
func (s *NotificationService) NotifyTicketEvent(ctx context.Context, ticket domain.Ticket, event, detail string) error {
	if s.users == nil || s.repository == nil || ticket.ID == 0 {
		return nil
	}
	var label string
	switch event {
	case "created":
		label = "created"
	case "assigned":
		label = "assignment changed"
	case "status_changed":
		label = "status changed"
	default:
		return nil
	}
	users, err := s.users.ListUsers(ctx)
	if err != nil {
		return err
	}
	activeUsers := make([]domain.User, 0, len(users))
	for _, user := range users {
		if user.Active {
			activeUsers = append(activeUsers, user)
		}
	}
	recipients := ticketNotificationRecipients(activeUsers, ticket)
	if len(recipients) == 0 {
		return nil
	}
	version := ticket.UpdatedAt
	if event == "created" || version.IsZero() {
		version = ticket.CreatedAt
	}
	if version.IsZero() || event != "created" {
		version = s.clock()
	}
	detail = strings.TrimSpace(detail)
	if detail == "" {
		detail = strings.TrimSpace(ticket.EmployeeName + ": " + ticket.Problem)
	}
	if len([]rune(detail)) > 1800 {
		detail = string([]rune(detail)[:1800])
	}
	input := domain.NotificationInput{
		EventKey: fmt.Sprintf("ticket:%d:event:%s:%s", ticket.ID, event, version.UTC().Format(time.RFC3339Nano)),
		Kind:     "ticket_" + event,
		Severity: "info",
		Title:    fmt.Sprintf("Ticket %s · %s", label, ticket.TicketNumber),
		Message:  detail,
		Link:     "/admin",
	}
	return s.repository.CreateForUsers(ctx, recipients, input)
}

// NotifyLaptopIssueAcceptance sends a receipt request only to the active account
// matching the employee who received the laptop.
func (s *NotificationService) NotifyLaptopIssueAcceptance(ctx context.Context, issue domain.InventoryIssue) error {
	if s.users == nil || s.repository == nil || issue.ID == 0 || issue.Category != "laptop" || issue.AssignmentType != "temporary" && issue.AssignmentType != "permanent" || issue.RecipientReceivedAt != nil {
		return nil
	}
	users, err := s.users.ListUsers(ctx)
	if err != nil {
		return err
	}
	recipients := laptopNotificationRecipients(users, issue.EmployeeName, issue.EmployeeID)
	if len(recipients) == 0 {
		return nil
	}
	createdAt := s.clock().UTC()
	input := domain.NotificationInput{
		EventKey: fmt.Sprintf("inventory:%d:laptop_receipt:%s", issue.ID, createdAt.Format(time.RFC3339Nano)),
		Kind:     "inventory_laptop_receipt",
		Severity: "warning",
		Title:    "Confirm laptop receipt",
		Message:  fmt.Sprintf("%s%s (%s) was assigned to you by %s. Confirm after you receive it.", issue.ItemName, laptopAssetLabel(issue.AssetTag), issue.AssignmentType, issue.IssuedBy),
		Link:     "/inventory/laptops",
	}
	return s.repository.CreateForUsers(ctx, recipients, input)
}

func laptopAssetLabel(assetTag string) string {
	if strings.TrimSpace(assetTag) == "" {
		return ""
	}
	return " · " + strings.TrimSpace(assetTag)
}

func laptopNotificationRecipients(users []domain.User, employeeName, employeeID string) []uint {
	nameKey := compactAssignedUser(employeeName)
	idKey := compactAssignedUser(employeeID)
	if nameKey == "" && idKey == "" {
		return nil
	}
	recipients := make([]uint, 0, 1)
	for _, user := range users {
		if !user.Active {
			continue
		}
		usernameKey := compactAssignedUser(user.Username)
		displayKey := compactAssignedUser(user.DisplayName)
		if nameKey != "" && (nameKey == usernameKey || nameKey == displayKey) || idKey != "" && idKey == usernameKey {
			recipients = append(recipients, user.ID)
		}
	}
	return recipients
}

func compactAssignedUser(value string) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsLetter(char) || unicode.IsNumber(char) {
			return unicode.ToLower(char)
		}
		return -1
	}, strings.TrimSpace(value))
}

func attentionKind(now, dueAt time.Time, window time.Duration) (kind, severity string) {
	if !dueAt.After(now) {
		return "overdue", "urgent"
	}
	if dueAt.Sub(now) <= window {
		return "due_soon", "warning"
	}
	return "", ""
}

func notificationRecipients(users []domain.User, assignee string) []uint {
	assignee = normalizeAssignedUser(assignee)
	if assignee == "" {
		return nil
	}
	var usernameMatches, displayNameMatches []uint
	for _, user := range users {
		if !user.Active {
			continue
		}
		if assignee == normalizeAssignedUser(user.Username) {
			usernameMatches = append(usernameMatches, user.ID)
		}
		if assignee == normalizeAssignedUser(user.DisplayName) {
			displayNameMatches = append(displayNameMatches, user.ID)
		}
	}
	// Prefer a unique username match. Otherwise send by display name only when
	// it identifies exactly one active account. If names are ambiguous, do not
	// leak the notification to multiple people.
	if len(usernameMatches) == 1 {
		return usernameMatches
	}
	if len(usernameMatches) > 1 {
		return nil
	}
	if len(displayNameMatches) == 1 {
		return displayNameMatches
	}
	return nil
}

func taskNotificationRecipients(users []domain.User, task domain.Task) []uint {
	return notificationRecipients(users, task.AssignedTo)
}

func ticketNotificationRecipients(users []domain.User, ticket domain.Ticket) []uint {
	return notificationRecipients(users, ticket.AssignedTo)
}

func normalizeAssignedUser(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
}

func (s *NotificationService) List(ctx context.Context, userID uint, unreadOnly bool, limit int) ([]domain.Notification, int64, error) {
	notifications, err := s.repository.ListForUser(ctx, userID, unreadOnly, limit)
	if err != nil {
		return nil, 0, err
	}
	count, err := s.repository.CountUnread(ctx, userID)
	return notifications, count, err
}

func (s *NotificationService) MarkRead(ctx context.Context, userID, notificationID uint) (bool, error) {
	return s.repository.MarkRead(ctx, userID, notificationID)
}

func (s *NotificationService) MarkAllRead(ctx context.Context, userID uint) error {
	return s.repository.MarkAllRead(ctx, userID)
}

func (s *NotificationService) ConfirmLaptopIssueReceipt(ctx context.Context, userID, issueID uint, receiverName, note string) (bool, error) {
	return s.repository.ConfirmLaptopIssueReceipt(ctx, userID, issueID, receiverName, note)
}
