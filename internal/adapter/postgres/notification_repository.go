package postgres

import (
	"context"
	"time"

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
	query := r.db.WithContext(ctx).Model(&notificationRecord{}).Where("user_id = ?", userID)
	query = onlyAssignedWorkNotifications(query, userID)
	query = latestNotificationPerWorkItem(query)
	if unreadOnly {
		query = query.Where("read_at IS NULL")
	}
	records := make([]notificationRecord, 0)
	if err := query.Order("created_at DESC, id DESC").Limit(limit).Find(&records).Error; err != nil {
		return nil, err
	}
	notifications := make([]domain.Notification, 0, len(records))
	for _, record := range records {
		notifications = append(notifications, record.toDomain())
	}
	return notifications, nil
}

func (r *NotificationRepository) CountUnread(ctx context.Context, userID uint) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&notificationRecord{}).Where("user_id = ? AND read_at IS NULL", userID)
	query = onlyAssignedWorkNotifications(query, userID)
	err := latestNotificationPerWorkItem(query).Count(&count).Error
	return count, err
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
		OR (notifications.event_key NOT LIKE 'ticket:%' AND notifications.event_key NOT LIKE 'task:%')
	)`, userID, userID)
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

func (r *NotificationRepository) ReopenAssignedWork(ctx context.Context, userID uint) error {
	query := r.db.WithContext(ctx).Model(&notificationRecord{}).Where("user_id = ?", userID)
	query = onlyAssignedWorkNotifications(query, userID)
	query = latestNotificationPerWorkItem(query)
	query = query.Where("(notifications.event_key LIKE 'ticket:%' OR notifications.event_key LIKE 'task:%')")
	return query.UpdateColumn("read_at", gorm.Expr("NULL")).Error
}

func (r *NotificationRepository) MarkRead(ctx context.Context, userID, notificationID uint) (bool, error) {
	readAt := time.Now().UTC()
	result := r.db.WithContext(ctx).Model(&notificationRecord{}).
		Where("id = ? AND user_id = ? AND read_at IS NULL", notificationID, userID).
		Update("read_at", readAt)
	return result.RowsAffected > 0, result.Error
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Model(&notificationRecord{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", time.Now().UTC()).Error
}
