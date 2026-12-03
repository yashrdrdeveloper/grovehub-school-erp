package impl

import (
	"context"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/operations/cancel"
	"grovehub/services/identity/internal/app/services/approval/operations/create"
	"grovehub/services/identity/internal/app/services/approval/operations/decision"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Service
type Service struct {
	creator   create.Operation
	decider   decision.Operation
	canceller cancel.Operation
}

var _ approval.Service = (*Service)(nil)

func New(creator create.Operation, decider decision.Operation, canceller cancel.Operation) approval.Service {
	return &Service{creator: creator, decider: decider, canceller: canceller}
}

func (service *Service) CreateLifecycle(ctx context.Context, request dto.CreateLifecycle) (entity.ApprovalRequest, error) {
	if utils.IsNull(service) || utils.IsNull(service.creator) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return service.creator.CreateLifecycle(ctx, request)
}

func (service *Service) CreatePermissions(ctx context.Context, request dto.CreatePermissions) (entity.ApprovalRequest, error) {
	if utils.IsNull(service) || utils.IsNull(service.creator) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return service.creator.CreatePermissions(ctx, request)
}

func (service *Service) CreateAssignment(ctx context.Context, request dto.CreateAssignment) (entity.ApprovalRequest, error) {
	if utils.IsNull(service) || utils.IsNull(service.creator) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return service.creator.CreateAssignment(ctx, request)
}

func (service *Service) Decide(ctx context.Context, request dto.Review) (entity.ApprovalRequest, error) {
	if utils.IsNull(service) || utils.IsNull(service.decider) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return service.decider.Decide(ctx, request)
}

func (service *Service) Cancel(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error) {
	if utils.IsNull(service) || utils.IsNull(service.canceller) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return service.canceller.Cancel(ctx, requestID, version)
}
