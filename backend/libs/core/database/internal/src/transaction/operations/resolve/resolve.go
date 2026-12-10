package resolve

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grovehub/libs/core/database/internal/src/transaction/helpers"
)

var ErrForeignTransaction = errors.New("transaction belongs to a different database pool")

// Database returns the context-bound transaction or the supplied fallback.
func Database(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if state, ok := helpers.FromContext(ctx); ok {
		return state.Database(ctx, fallback, ErrForeignTransaction)
	}
	return fallback.WithContext(ctx)
}
