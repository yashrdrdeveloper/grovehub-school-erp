package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/services/foundation/internal/app/repository/contact/constants/query"
)

// CheckSchema verifies that the required table and columns can be read.
func CheckSchema(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Exec(query.CheckStorage).Error
}
