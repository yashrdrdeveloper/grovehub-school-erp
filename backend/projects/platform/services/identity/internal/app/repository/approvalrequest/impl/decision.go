package impl

import (
	"context"

	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/repository/approvalrequest/constants/query"
)

func (repository *Repository) Advance(ctx context.Context, before entity.ApprovalRequest, next entity.ApprovalRequest) error {
	if !repository.available(ctx) || !database.TransactionActive(ctx) {
		return database.ErrMissingDatabase
	}
	if utils.IsNotEqual(before.TenantID, next.TenantID) || utils.IsNotEqual(before.RequestID, next.RequestID) || utils.IsNotEqual(next.Version, before.Version+1) {
		return approval.ErrInvalid
	}
	result := repository.dbFor(ctx).Exec(query.Advance, next.Status, next.CurrentStep, next.Version, next.UpdatedAt, before.TenantID, before.RequestID, before.Version, before.Status, before.CurrentStep)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return approval.ErrConflict
	}
	return nil
}
