package impl

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/operations/cancel"
	cancelimpl "grovehub/services/identity/internal/app/services/approval/operations/cancel/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/create"
	createimpl "grovehub/services/identity/internal/app/services/approval/operations/create/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/decision"
	decisionimpl "grovehub/services/identity/internal/app/services/approval/operations/decision/impl"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Service
type Service struct {
	creator   create.Operation
	decider   decision.Operation
	canceller cancel.Operation
}

var _ approval.Service = (*Service)(nil)

func New(repository repo.Repository, locker authority.Locker, authorizer authorization.Service, snapshots authrepo.Repository, accounts accountrepo.Reader, roles rolerepo.Repository, assignments accountrole.Repository) approval.Service {
	// Preserve fail-closed construction when any of the original required dependencies are absent.
	if repository == nil || locker == nil || authorizer == nil || snapshots == nil || accounts == nil || roles == nil {
		return &Service{
			creator:   createimpl.New(nil, nil, nil, nil, nil, nil),
			decider:   decisionimpl.New(nil, nil, nil),
			canceller: cancelimpl.New(nil, nil, nil),
		}
	}
	return &Service{
		creator:   createimpl.New(repository, locker, authorizer, accounts, roles, assignments),
		decider:   decisionimpl.New(repository, locker, snapshots),
		canceller: cancelimpl.New(repository, locker, snapshots),
	}
}

func (service *Service) CreateLifecycle(ctx context.Context, request dto.CreateLifecycle) (entity.ApprovalRequest, error) {
	return service.creator.CreateLifecycle(ctx, request)
}

func (service *Service) CreatePermissions(ctx context.Context, request dto.CreatePermissions) (entity.ApprovalRequest, error) {
	return service.creator.CreatePermissions(ctx, request)
}

func (service *Service) CreateAssignment(ctx context.Context, request dto.CreateAssignment) (entity.ApprovalRequest, error) {
	return service.creator.CreateAssignment(ctx, request)
}

func (service *Service) Decide(ctx context.Context, request dto.Review) (entity.ApprovalRequest, error) {
	return service.decider.Decide(ctx, request)
}

func (service *Service) Cancel(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error) {
	return service.canceller.Cancel(ctx, requestID, version)
}
