package postgres

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ticket-system/internal/domain"
)

type notificationRecord struct {
	ID        uint       `gorm:"primaryKey"`
	UserID    uint       `gorm:"not null;uniqueIndex:idx_notifications_user_event;index:idx_notifications_user_created,priority:1"`
	EventKey  string     `gorm:"size:180;not null;uniqueIndex:idx_notifications_user_event"`
	Kind      string     `gorm:"size:32;not null;index"`
	Severity  string     `gorm:"size:16;not null"`
	Title     string     `gorm:"size:180;not null"`
	Message   string     `gorm:"size:2000;not null"`
	Link      string     `gorm:"size:240;not null"`
	ReadAt    *time.Time `gorm:"index:idx_notifications_user_created,priority:2"`
	CreatedAt time.Time  `gorm:"index:idx_notifications_user_created,priority:3"`
}

func (notificationRecord) TableName() string { return "notifications" }

func (r notificationRecord) toDomain() domain.Notification {
	return domain.Notification{
		ID: r.ID, Kind: r.Kind, Severity: r.Severity, Title: r.Title,
		Message: r.Message, Link: r.Link, ReadAt: r.ReadAt, CreatedAt: r.CreatedAt,
	}
}

type NotificationRepository struct{ db *gorm.DB }

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Migrate() error {
	return applySchemaMigration(r.db, "notifications.0001_initial_schema", func(tx *gorm.DB) error {
		return tx.AutoMigrate(&notificationRecord{})
	})
}

func (r *NotificationRepository) CreateForUsers(ctx context.Context, userIDs []uint, input domain.NotificationInput) error {
	if len(userIDs) == 0 {
		return nil
	}
	seen := make(map[uint]struct{}, len(userIDs))
	records := make([]notificationRecord, 0, len(userIDs))
	for _, userID := range userIDs {
		if userID == 0 {
			continue
		}
		if _, exists := seen[userID]; exists {
			continue
		}
		seen[userID] = struct{}{}
		records = append(records, notificationRecord{
			UserID: userID, EventKey: input.EventKey, Kind: input.Kind,
			Severity: input.Severity, Title: input.Title,
			Message: input.Message, Link: input.Link,
		})
	}
	if len(records) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&records, 50).Error
}

func (r *NotificationRepository) ListForUser(ctx context.Context, userID uint, unreadOnly bool, limit int) ([]domain.Notification, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	if r.db.Dialector.Name() == "sqlite" {
		records, err := r.sqliteNotificationsForUser(ctx, userID, unreadOnly, limit)
		if err != nil {
			return nil, err
		}
		return r.notificationViews(ctx, records), nil
	}
	query := r.db.WithContext(ctx).Model(&notificationRecord{}).Where("user_id = ?", userID)
	query = onlyAssignedWorkNotifications(query, userID)
	query = latestNotificationPerWorkItem(query)
	if unreadOnly {
		// Ticket and task alerts represent unfinished work: opening or marking
		// them read must not remove them before the underlying item is done.
		query = query.Where("read_at IS NULL OR event_key LIKE 'ticket:%' OR event_key LIKE 'task:%'")
	}
	records := make([]notificationRecord, 0)
	if err := query.Order("created_at DESC, id DESC").Limit(limit).Find(&records).Error; err != nil {
		return nil, err
	}
	return r.notificationViews(ctx, records), nil
}

func (r *NotificationRepository) notificationViews(ctx context.Context, records []notificationRecord) []domain.Notification {
	notifications := make([]domain.Notification, 0, len(records))
	for _, record := range records {
		notification := record.toDomain()
		if strings.HasPrefix(record.EventKey, "task:") {
			parts := strings.SplitN(record.EventKey, ":", 3)
			if len(parts) > 1 {
				if taskID, err := strconv.ParseUint(parts[1], 10, 64); err == nil && taskID > 0 {
					idText := strconv.FormatUint(taskID, 10)
					if len(idText) < 6 {
						idText = strings.Repeat("0", 6-len(idText)) + idText
					}
					notification.Link = "/admin/tasks?q=TSK-" + idText
				}
			}
		} else if strings.HasPrefix(record.EventKey, "ticket:") {
			parts := strings.SplitN(record.EventKey, ":", 3)
			if len(parts) > 1 {
				if ticketID, err := strconv.ParseUint(parts[1], 10, 64); err == nil && ticketID > 0 {
					var ticket ticketRecord
					if err := r.db.WithContext(ctx).Select("ticket_number").First(&ticket, ticketID).Error; err == nil && ticket.TicketNumber != "" {
						notification.Link = "/admin?q=" + ticket.TicketNumber
					}
				}
			}
		}
		notifications = append(notifications, notification)
	}
	return notifications
}

func (r *NotificationRepository) CountUnread(ctx context.Context, userID uint) (int64, error) {
	if r.db.Dialector.Name() == "sqlite" {
		records, err := r.sqliteNotificationsForUser(ctx, userID, true, 0)
		return int64(len(records)), err
	}
	var count int64
	query := r.db.WithContext(ctx).Model(&notificationRecord{}).Where("user_id = ? AND (read_at IS NULL OR event_key LIKE 'ticket:%' OR event_key LIKE 'task:%')", userID)
	query = onlyAssignedWorkNotifications(query, userID)
	err := latestNotificationPerWorkItem(query).Count(&count).Error
	return count, err
}

// SQLite is supported for local development, but its SQL dialect does not
// implement the PostgreSQL-only regex and split_part expressions below. Keep
// the same visibility rules in Go so notifications behave the same on either
// database.
func (r *NotificationRepository) sqliteNotificationsForUser(ctx context.Context, userID uint, unreadOnly bool, limit int) ([]notificationRecord, error) {
	var user userRecord
	if err := r.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return []notificationRecord{}, nil
		}
		return nil, err
	}
	if !user.Active {
		return []notificationRecord{}, nil
	}
	var records []notificationRecord
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC, id DESC").Find(&records).Error; err != nil {
		return nil, err
	}

	visible := make([]notificationRecord, 0, len(records))
	seenWork := make(map[string]struct{})
	for _, record := range records {
		parts := strings.SplitN(record.EventKey, ":", 3)
		isWork := len(parts) >= 2 && (parts[0] == "ticket" || parts[0] == "task")
		if unreadOnly && record.ReadAt != nil && !isWork {
			continue
		}
		if len(parts) >= 2 {
			switch parts[0] {
			case "ticket":
				id, err := strconv.ParseUint(parts[1], 10, 64)
				if err != nil || id == 0 {
					continue
				}
				var ticket ticketRecord
				lookupErr := r.db.WithContext(ctx).First(&ticket, id).Error
				if lookupErr != nil && !errors.Is(lookupErr, gorm.ErrRecordNotFound) {
					return nil, lookupErr
				}
				if lookupErr != nil || !isOpenWorkStatus(ticket.Status) || !sameAssignedUser(ticket.AssignedTo, user) {
					continue
				}
			case "task":
				id, err := strconv.ParseUint(parts[1], 10, 64)
				if err != nil || id == 0 {
					continue
				}
				var task taskRecord
				lookupErr := r.db.WithContext(ctx).First(&task, id).Error
				if lookupErr != nil && !errors.Is(lookupErr, gorm.ErrRecordNotFound) {
					return nil, lookupErr
				}
				if lookupErr != nil || !isOpenWorkStatus(task.Status) || !sameAssignedUser(task.AssignedTo, user) {
					continue
				}
			case "inventory":
				if record.Kind != "inventory_laptop_receipt" {
					continue
				}
				id, err := strconv.ParseUint(parts[1], 10, 64)
				if err != nil || id == 0 {
					continue
				}
				var issue inventoryIssueRecord
				lookupErr := r.db.WithContext(ctx).First(&issue, id).Error
				if lookupErr != nil && !errors.Is(lookupErr, gorm.ErrRecordNotFound) {
					return nil, lookupErr
				}
				if lookupErr != nil || !openLaptopReceipt(issue) || !sameLaptopRecipient(issue, user) {
					continue
				}
			}
		}

		if isWork {
			key := parts[0] + ":" + parts[1]
			if _, exists := seenWork[key]; exists {
				continue
			}
			seenWork[key] = struct{}{}
		}
		visible = append(visible, record)
		if limit > 0 && len(visible) >= limit {
			break
		}
	}
	return visible, nil
}

func isOpenWorkStatus(status string) bool {
	status = strings.ToLower(strings.TrimSpace(status))
	return status == "pending" || status == "in_progress"
}

func sameAssignedUser(assignedTo string, user userRecord) bool {
	assigned := normalizeNotificationName(assignedTo)
	return assigned != "" && (assigned == normalizeNotificationName(user.DisplayName) || assigned == normalizeNotificationName(user.Username))
}

func normalizeNotificationName(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
}

func openLaptopReceipt(issue inventoryIssueRecord) bool {
	return issue.Category == "laptop" &&
		(issue.AssignmentType == "temporary" || issue.AssignmentType == "permanent") &&
		(issue.Status == "issued" || issue.Status == "partially_returned") &&
		issue.ReturnedQuantity < issue.Quantity && issue.RecipientReceivedAt == nil
}

func sameLaptopRecipient(issue inventoryIssueRecord, user userRecord) bool {
	compact := func(value string) string {
		return strings.Map(func(char rune) rune {
			if unicode.IsLetter(char) || unicode.IsNumber(char) {
				return unicode.ToLower(char)
			}
			return -1
		}, value)
	}
	name := compact(issue.EmployeeName)
	username := compact(user.Username)
	return name != "" && (name == compact(user.DisplayName) || name == username) ||
		compact(issue.EmployeeID) != "" && compact(issue.EmployeeID) == username
}

// onlyAssignedWorkNotifications also hides legacy copies that were previously
// broadcast to administrators, task creators, or every agent. New notifications
// are already created for the assignee alone; this DB scope protects old rows.
func onlyAssignedWorkNotifications(query *gorm.DB, userID uint) *gorm.DB {
	return query.Where(`(
		(notifications.event_key LIKE 'ticket:%' AND EXISTS (
			SELECT 1 FROM tickets AS assigned_ticket
			JOIN users AS assigned_user ON assigned_user.id = ? AND assigned_user.active = TRUE
			WHERE assigned_ticket.id = CASE
				WHEN split_part(notifications.event_key, ':', 2) ~ '^[0-9]+$'
				THEN split_part(notifications.event_key, ':', 2)::bigint ELSE 0 END
			AND regexp_replace(lower(trim(assigned_ticket.assigned_to)), E'\\s+', ' ', 'g') IN (
				regexp_replace(lower(trim(assigned_user.display_name)), E'\\s+', ' ', 'g'),
				regexp_replace(lower(trim(assigned_user.username)), E'\\s+', ' ', 'g')
			)
			AND lower(trim(assigned_ticket.status)) IN ('pending', 'in_progress')
		))
		OR (notifications.event_key LIKE 'task:%' AND EXISTS (
			SELECT 1 FROM tasks AS assigned_task
			JOIN users AS assigned_user ON assigned_user.id = ? AND assigned_user.active = TRUE
			WHERE assigned_task.id = CASE
				WHEN split_part(notifications.event_key, ':', 2) ~ '^[0-9]+$'
				THEN split_part(notifications.event_key, ':', 2)::bigint ELSE 0 END
			AND regexp_replace(lower(trim(assigned_task.assigned_to)), E'\\s+', ' ', 'g') IN (
				regexp_replace(lower(trim(assigned_user.display_name)), E'\\s+', ' ', 'g'),
				regexp_replace(lower(trim(assigned_user.username)), E'\\s+', ' ', 'g')
			)
			AND lower(trim(assigned_task.status)) IN ('pending', 'in_progress')
		))
		OR (notifications.event_key LIKE 'inventory:%' AND notifications.kind = 'inventory_laptop_receipt' AND EXISTS (
			SELECT 1 FROM inventory_issues AS assigned_laptop_issue
			JOIN users AS assigned_user ON assigned_user.id = ? AND assigned_user.active = TRUE
			WHERE assigned_laptop_issue.id = CASE
				WHEN split_part(notifications.event_key, ':', 2) ~ '^[0-9]+$'
				THEN split_part(notifications.event_key, ':', 2)::bigint ELSE 0 END
			AND assigned_laptop_issue.category = 'laptop'
			AND assigned_laptop_issue.assignment_type IN ('temporary', 'permanent')
			AND assigned_laptop_issue.status IN ('issued', 'partially_returned')
			AND assigned_laptop_issue.returned_quantity < assigned_laptop_issue.quantity
			AND assigned_laptop_issue.recipient_received_at IS NULL
			AND (
				regexp_replace(lower(trim(assigned_laptop_issue.employee_name)), '[^[:alnum:]]', '', 'g') IN (
					regexp_replace(lower(trim(assigned_user.display_name)), '[^[:alnum:]]', '', 'g'),
					regexp_replace(lower(trim(assigned_user.username)), '[^[:alnum:]]', '', 'g')
				)
				OR regexp_replace(lower(trim(assigned_laptop_issue.employee_id)), '[^[:alnum:]]', '', 'g') =
					regexp_replace(lower(trim(assigned_user.username)), '[^[:alnum:]]', '', 'g')
			)
		))
		OR (notifications.event_key NOT LIKE 'ticket:%' AND notifications.event_key NOT LIKE 'task:%' AND notifications.event_key NOT LIKE 'inventory:%')
	)`, userID, userID, userID)
}

func latestNotificationPerWorkItem(query *gorm.DB) *gorm.DB {
	return query.Where(`(
		(notifications.event_key NOT LIKE 'ticket:%' AND notifications.event_key NOT LIKE 'task:%')
		OR NOT EXISTS (
			SELECT 1 FROM notifications AS newer_notification
			WHERE newer_notification.user_id = notifications.user_id
			AND split_part(newer_notification.event_key, ':', 1) = split_part(notifications.event_key, ':', 1)
			AND split_part(newer_notification.event_key, ':', 2) = split_part(notifications.event_key, ':', 2)
			AND (newer_notification.created_at > notifications.created_at
				OR (newer_notification.created_at = notifications.created_at AND newer_notification.id > notifications.id))
		)
	)`)
}

func (r *NotificationRepository) MarkRead(ctx context.Context, userID, notificationID uint) (bool, error) {
	readAt := time.Now().UTC()
	result := r.db.WithContext(ctx).Model(&notificationRecord{}).
		Where("id = ? AND user_id = ? AND read_at IS NULL AND kind <> ? AND event_key NOT LIKE 'ticket:%' AND event_key NOT LIKE 'task:%'", notificationID, userID, "inventory_laptop_receipt").
		Update("read_at", readAt)
	return result.RowsAffected > 0, result.Error
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Model(&notificationRecord{}).
		Where("user_id = ? AND read_at IS NULL AND kind <> ? AND event_key NOT LIKE 'ticket:%' AND event_key NOT LIKE 'task:%'", userID, "inventory_laptop_receipt").
		Update("read_at", time.Now().UTC()).Error
}

func (r *NotificationRepository) ConfirmLaptopIssueReceipt(ctx context.Context, userID, issueID uint, receiverName, note string) (bool, error) {
	if userID == 0 || issueID == 0 || strings.TrimSpace(receiverName) == "" {
		return false, nil
	}
	confirmed := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var issue inventoryIssueRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&issue, issueID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}
		var actor userRecord
		if err := tx.First(&actor, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}
		compact := func(value string) string {
			return strings.Map(func(char rune) rune {
				if unicode.IsLetter(char) || unicode.IsNumber(char) {
					return unicode.ToLower(char)
				}
				return -1
			}, strings.TrimSpace(value))
		}
		actorUsername, actorDisplayName := compact(actor.Username), compact(actor.DisplayName)
		isRecipient := compact(issue.EmployeeName) != "" && (compact(issue.EmployeeName) == actorUsername || compact(issue.EmployeeName) == actorDisplayName) || compact(issue.EmployeeID) != "" && compact(issue.EmployeeID) == actorUsername
		canConfirm := isRecipient || actor.Role == "admin" || actor.Role == "manager" || actor.Role == "agent"
		if !actor.Active || !canConfirm ||
			issue.Category != "laptop" || issue.AssignmentType != "temporary" && issue.AssignmentType != "permanent" || issue.Status != "issued" && issue.Status != "partially_returned" || issue.ReturnedQuantity >= issue.Quantity {
			return nil
		}
		var teamMembers []userRecord
		if err := tx.Where("active = ? AND role IN ?", true, []string{"admin", "manager", "agent"}).Order("display_name ASC, username ASC").Find(&teamMembers).Error; err != nil {
			return err
		}
		var receiver *userRecord
		for index := range teamMembers {
			member := &teamMembers[index]
			if compact(receiverName) == compact(member.DisplayName) || compact(receiverName) == compact(member.Username) {
				receiver = member
				break
			}
		}
		if receiver == nil {
			return nil
		}
		if issue.RecipientReceivedAt == nil {
			now := time.Now().UTC()
			actorName := strings.TrimSpace(actor.DisplayName)
			if actorName == "" {
				actorName = actor.Username
			}
			receivedBy := strings.TrimSpace(receiver.DisplayName)
			if receivedBy == "" {
				receivedBy = receiver.Username
			}
			note = strings.TrimSpace(note)
			updates := map[string]any{
				"recipient_received_at":   now,
				"recipient_received_by":   actorName,
				"recipient_received_name": receivedBy,
				"recipient_note":          note,
			}
			receiptIssue := issue
			receiptIssue.Quantity = issue.Quantity - issue.ReturnedQuantity
			autoTicketNumber, err := createInventoryHandoverTicketTx(tx, receiptIssue, actorName, "received")
			if err != nil {
				return err
			}
			issue.AutoTicketNumber = autoTicketNumber
			updates["auto_ticket_number"] = autoTicketNumber
			if err := tx.Model(&issue).Updates(updates).Error; err != nil {
				return err
			}
			movementNote := "Received by IT team member: " + receivedBy
			if !strings.EqualFold(actorName, receivedBy) {
				movementNote += " · Confirmation recorded by: " + actorName
			}
			if note != "" {
				movementNote += " · Note: " + note
			}
			if err := tx.Create(&inventoryMovementRecord{
				ItemID: issue.ItemID, IssueID: issue.ID, ItemName: issue.ItemName, Category: issue.Category,
				MovementType: "receipt_confirmed", Quantity: issue.Quantity - issue.ReturnedQuantity,
				EmployeeName: issue.EmployeeName, EmployeeID: issue.EmployeeID, Department: issue.Department, EmployeePhone: issue.EmployeePhone,
				AutoTicketNumber: autoTicketNumber, AssignmentType: issue.AssignmentType, ActorName: actorName,
				Notes: movementNote, CreatedAt: now,
			}).Error; err != nil {
				return err
			}
			issueIDText := strconv.FormatUint(uint64(issue.ID), 10)
			eventPrefix := "inventory:" + issueIDText + ":laptop_receipt:%"
			if err := tx.Model(&notificationRecord{}).
				Where("kind = ? AND event_key LIKE ? AND read_at IS NULL", "inventory_laptop_receipt", eventPrefix).
				Update("read_at", now).Error; err != nil {
				return err
			}
		}
		confirmed = true
		return nil
	})
	return confirmed, err
}
