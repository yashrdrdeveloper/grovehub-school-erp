package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	approval "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/repository/approvalrequest/constants/query"
)

func (repository *Repository) Insert(ctx context.Context, request entity.ApprovalRequest) error {
	if !repository.available(ctx) || !coredatabase.TransactionActive(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	if utils.IsEmpty(request.TenantID) || utils.IsEmpty(request.RequestID) {
		return approval.ErrInvalid
	}
	return repository.dbFor(ctx).Exec(query.InsertRequest, request.RequestID, request.TenantID, request.PolicyID, request.RequesterID, request.RequestType, string(request.Payload), request.PayloadSHA256, request.Reason, request.IdempotencyKey, request.Status, request.CurrentStep, request.StepCount, request.Version, request.ExpiresAt, request.CreatedAt, request.UpdatedAt).Error
}
