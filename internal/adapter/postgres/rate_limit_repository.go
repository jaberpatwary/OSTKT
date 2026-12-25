package postgres

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type rateLimitWindowRecord struct {
	Key        string    `gorm:"primaryKey;size:180"`
	WindowFrom time.Time `gorm:"not null"`
	Count      int       `gorm:"not null;default:0"`
	UpdatedAt  time.Time `gorm:"index"`
}

func (rateLimitWindowRecord) TableName() string { return "rate_limit_windows" }

type RateLimitRepository struct{ db *gorm.DB }

func NewRateLimitRepository(db *gorm.DB) *RateLimitRepository {
	return &RateLimitRepository{db: db}
}

func (r *RateLimitRepository) Migrate() error {
	return applySchemaMigration(r.db, "rate_limits.0001_initial_schema", func(tx *gorm.DB) error {
		return tx.AutoMigrate(&rateLimitWindowRecord{})
	})
}

// Allow increments a fixed-window counter in the shared database so separate
// app processes enforce the same login and assistant limits.
func (r *RateLimitRepository) Allow(ctx context.Context, key string, maximum int, window time.Duration, now time.Time) (bool, error) {
	if key == "" || maximum <= 0 || window <= 0 {
		return false, errors.New("invalid rate limit configuration")
	}
	allowed := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("updated_at < ?", now.UTC().Add(-24*time.Hour)).Delete(&rateLimitWindowRecord{}).Error; err != nil {
			return err
		}
		record := rateLimitWindowRecord{Key: key, WindowFrom: now.UTC(), UpdatedAt: now.UTC()}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&record).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&record, "key = ?", key).Error; err != nil {
			return err
		}
		if now.Before(record.WindowFrom) || now.Sub(record.WindowFrom) >= window {
			record.WindowFrom = now.UTC()
			record.Count = 0
		}
		if record.Count >= maximum {
			return nil
		}
		record.Count++
		record.UpdatedAt = now.UTC()
		if err := tx.Model(&rateLimitWindowRecord{}).Where("key = ?", key).
			Updates(map[string]any{"window_from": record.WindowFrom, "count": record.Count, "updated_at": record.UpdatedAt}).Error; err != nil {
			return err
		}
		allowed = true
		return nil
	})
	return allowed, err
}

func (r *RateLimitRepository) Clear(ctx context.Context, key string) error {
	return r.db.WithContext(ctx).Where("key = ?", key).Delete(&rateLimitWindowRecord{}).Error
}
