package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (operation *Operation) CreateLifecycle(ctx context.Context, request dto.CreateLifecycle) (entity.ApprovalRequest, error) {
	if utils.IsNull(ctx) {
		return entity.ApprovalRequest{}, principal.ErrAuthenticationRequired
	}

	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if !operation.available() {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	request, err = coreannotation.Process(request, operation.validator.LifecycleRules())
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	code, payload, digest, err := helpers.BuildLifecycle(request)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return operation.chain.Run(ctx, flows.Create{
		Actor:          actor,
		RequestType:    request.Type,
		Permission:     code,
		Reason:         request.Reason,
		IdempotencyKey: request.IdempotencyKey,
		Payload:        payload,
		Digest:         digest,
		Validate: func(tx context.Context) error {
			return validate.Target(tx, operation.accounts, operation.roles, actor.TenantID, request)
		},
	})
}
