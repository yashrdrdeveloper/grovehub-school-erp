package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (operation *Operation) CreateAssignment(ctx context.Context, request dto.CreateAssignment) (entity.ApprovalRequest, error) {
	if utils.IsNull(ctx) {
		return entity.ApprovalRequest{}, principal.ErrAuthenticationRequired
	}

	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if !operation.available() || utils.IsNull(operation.assignments) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	request, err = coreannotation.Process(request, operation.validator.AssignmentRules())
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	payload, digest, err := helpers.EncodeIntent(request.Intent)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return operation.chain.Run(ctx, flows.Create{
		Actor:          actor,
		RequestType:    kind.RoleAssignmentChange,
		Permission:     authconstants.AccountRoleAssign,
		Reason:         request.Reason,
		IdempotencyKey: request.IdempotencyKey,
		Payload:        payload,
		Digest:         digest,
		Validate: func(tx context.Context) error {
			return validate.Assignment(tx, operation.assignments, operation.authorizer, actor.TenantID, request.Intent)
		},
	})
}
