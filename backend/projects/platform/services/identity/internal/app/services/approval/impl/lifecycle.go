package impl

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (service *Service) CreateLifecycle(ctx context.Context, request dto.CreateLifecycle) (entity.ApprovalRequest, error) {
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if !service.available() {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	request, code, payload, digest, err := helpers.NormalizeLifecycle(request)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return service.create(ctx, actor, request.Type, code, request.Reason, request.IdempotencyKey, payload, digest, func(tx context.Context) error {
		return validate.Target(tx, service.accounts, service.roles, actor.TenantID, request)
	})
}
