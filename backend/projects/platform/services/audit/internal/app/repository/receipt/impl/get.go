package impl

import (
	"context"
	"database/sql"
	"errors"
	"gorm.io/gorm"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/entity"
	queries "grovehub/services/audit/internal/app/repository/receipt/constants/query"
	"grovehub/services/audit/internal/app/repository/receipt/helpers"
)

func (repository *Repository) Get(ctx context.Context, target scope.Target, executionID string) (entity.MutationReceipt, error) {
	if target.Level != scope.Tenant || scope.ValidateTarget(target) != nil {
		return entity.MutationReceipt{}, scope.ErrDenied
	}
	value, err := helpers.Scan(repository.db.WithContext(ctx).Raw(queries.Get, target.ProjectID, target.TenantID, executionID).Row())
	if errors.Is(err, sql.ErrNoRows) {
		return value, gorm.ErrRecordNotFound
	}
	return value, err
}
