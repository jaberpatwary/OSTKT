package postgres

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// schemaMigrationRecord tracks one-time, versioned schema steps. When a model
// changes, add a new numbered migration instead of editing an applied step.
type schemaMigrationRecord struct {
	Name      string    `gorm:"primaryKey;size:180"`
	AppliedAt time.Time `gorm:"not null"`
}

func (schemaMigrationRecord) TableName() string { return "schema_migrations" }

func applySchemaMigration(db *gorm.DB, name string, apply func(*gorm.DB) error) error {
	if name == "" || apply == nil {
		return fmt.Errorf("invalid schema migration")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		// Serialize startup migrations across app replicas. SQLite test databases
		// already serialize writes and do not provide PostgreSQL advisory locks.
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(741852963::bigint)").Error; err != nil {
				return err
			}
		}
		if err := tx.AutoMigrate(&schemaMigrationRecord{}); err != nil {
			return err
		}

		var applied schemaMigrationRecord
		err := tx.First(&applied, "name = ?", name).Error
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := apply(tx); err != nil {
			return fmt.Errorf("apply %s: %w", name, err)
		}
		return tx.Create(&schemaMigrationRecord{Name: name, AppliedAt: time.Now().UTC()}).Error
	})
}
