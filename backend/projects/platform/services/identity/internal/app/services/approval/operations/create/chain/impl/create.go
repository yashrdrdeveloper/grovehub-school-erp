package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/operations/create/chain"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/approval/operations/create/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Runner struct {
	locker   authority.Locker
	strategy strategies.Creation
}

var _ chain.Runner = (*Runner)(nil)

func New(locker authority.Locker, strategy strategies.Creation) chain.Runner {
	return &Runner{locker: locker, strategy: strategy}
}

// @ChainOfResponsibility
func (runner *Runner) Run(ctx context.Context, flow flows.Create) (entity.ApprovalRequest, error) {
	if utils.IsNull(ctx) || utils.IsNull(runner) || utils.IsNull(runner.locker) ||
		utils.IsNull(runner.strategy) || utils.IsNull(flow.Validate) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}

	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if utils.IsNotEqual(actor.AccountID, flow.Actor.AccountID) || utils.IsNotEqual(actor.TenantID, flow.Actor.TenantID) {
		return entity.ApprovalRequest{}, authorization.ErrForbidden
	}

	var created entity.ApprovalRequest
	err = runner.locker.Run(ctx, flow.Actor.TenantID, func(tx context.Context) error {
		var err error
		created, _, err = corepipeline.RunService(tx, &flow,
			runner.strategy.Authorize,
			runner.strategy.Idempotency,
			runner.strategy.Validate,
			runner.strategy.ResolvePolicy,
			runner.strategy.Persist,
		)
		return err
	})
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return created, nil
}
