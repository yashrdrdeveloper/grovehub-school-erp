package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/approvalrequest"
	queries "grovehub/services/identity/internal/app/repository/approvalrequest/constants/query"
)

func (repository *Repository) FindByKey(ctx context.Context, tenantID string, requesterID string, key string) (entity.ApprovalRequest, error) {
	if !repository.available(ctx) || utils.IsEmpty(tenantID) || utils.IsEmpty(requesterID) || utils.IsEmpty(key) {
		return entity.ApprovalRequest{}, approval.ErrInvalid
	}

	var request entity.ApprovalRequest
	result := repository.dbFor(ctx).Raw(queries.FindByKey, tenantID, requesterID, key).Scan(&request)
	if result.Error != nil {
		return entity.ApprovalRequest{}, result.Error
	}
	if result.RowsAffected != 1 || utils.IsNotEqual(request.TenantID, tenantID) {
		return entity.ApprovalRequest{}, approval.ErrNotFound
	}
	if utils.IsNotEqual(request.RequesterID, requesterID) {
		return entity.ApprovalRequest{}, approval.ErrNotFound
	}
	return request, nil
}

func (repository *Repository) Lock(ctx context.Context, tenantID string, requestID string) (entity.ApprovalRequest, error) {
	if !repository.available(ctx) || utils.IsEmpty(tenantID) || utils.IsEmpty(requestID) {
		return entity.ApprovalRequest{}, approval.ErrInvalid
	}

	var request entity.ApprovalRequest
	result := repository.dbFor(ctx).Raw(queries.LockRequest, tenantID, requestID).Scan(&request)
	if result.Error != nil {
		return entity.ApprovalRequest{}, result.Error
	}
	if result.RowsAffected != 1 {
		return entity.ApprovalRequest{}, approval.ErrNotFound
	}
	if utils.IsNotEqual(request.RequestID, requestID) {
		return entity.ApprovalRequest{}, approval.ErrNotFound
	}
	return request, nil
}

func (repository *Repository) Step(ctx context.Context, tenantID string, requestID string, number int) (approval.Step, error) {
	if !repository.available(ctx) || utils.IsEmpty(tenantID) || utils.IsEmpty(requestID) || number < 1 {
		return approval.Step{}, approval.ErrInvalid
	}

	var step approval.Step
	result := repository.dbFor(ctx).Raw(queries.RequestStep, tenantID, requestID, number).Scan(&step)
	if result.Error != nil {
		return approval.Step{}, result.Error
	}
	if result.RowsAffected != 1 {
		return approval.Step{}, approval.ErrPolicy
	}
	return step, nil
}

func (repository *Repository) Decisions(ctx context.Context, tenantID string, requestID string) ([]approval.ReviewRecord, error) {
	if !repository.available(ctx) || utils.IsEmpty(tenantID) || utils.IsEmpty(requestID) {
		return nil, approval.ErrInvalid
	}

	var records []approval.ReviewRecord
	err := repository.dbFor(ctx).Raw(queries.Decisions, tenantID, requestID).Scan(&records).Error
	return records, err
}
