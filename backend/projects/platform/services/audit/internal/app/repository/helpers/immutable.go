package helpers

import (
	"context"

	"gorm.io/gorm"
)

// InsertImmutable owns a local database transaction. Do not join an arbitrary
// caller-bound transaction: restricted clients may originate from another DB.
// Both statements use the same ordered, parameterized arguments.
func InsertImmutable(ctx context.Context, db *gorm.DB, insertQuery, identicalQuery string, conflict error, args ...any) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Exec(insertQuery, args...)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 1 {
			return nil
		}

		var identical bool
		if err := tx.Raw(identicalQuery, args...).Scan(&identical).Error; err != nil {
			return err
		}
		if !identical {
			return conflict
		}
		return nil
	})
}
