package impl

import (
	"context"

	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/permission"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (operation *Operation) CreateAssignment(ctx context.Context, request dto.CreateAssignment) (entity.ApprovalRequest, error) {
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if !operation.available() || operation.assignments == nil {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	intent, err := helpers.NormalizeAssignment(request.Intent)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	reason, err := helpers.NormalizeReason(request.Reason, request.IdempotencyKey)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	payload, digest, err := helpers.EncodeIntent(intent)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return operation.create(ctx, actor, kind.RoleAssignmentChange, permission.AccountRoleAssign, reason, request.IdempotencyKey, payload, digest, func(tx context.Context) error {
		return validate.Assignment(tx, operation.assignments, operation.authorizer, actor.TenantID, intent)
	})
}
