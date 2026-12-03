package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	strategyimpl "grovehub/services/identity/internal/app/services/approval/operations/create/strategies/impl"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// @ChainOfResponsibility
func (operation *Operation) create(ctx context.Context, actor principal.Principal, requestType kind.RequestType, code permission.Code, reason string, key string, payload []byte, digest string, validate func(context.Context) error) (entity.ApprovalRequest, error) {
	flow := flows.Create{
		Actor: actor, RequestType: requestType, Permission: code, Reason: reason,
		IdempotencyKey: key, Payload: payload, Digest: digest, Validate: validate,
	}
	strategy := strategyimpl.New(operation.repository, operation.authorizer)
	var created entity.ApprovalRequest
	err := operation.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		var err error
		created, _, err = corepipeline.RunService(tx, &flow,
			strategy.Authorize,
			strategy.Idempotency,
			strategy.Validate,
			strategy.ResolvePolicy,
			strategy.Persist,
		)
		return err
	})
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return created, nil
}
