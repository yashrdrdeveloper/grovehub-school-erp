package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
)

func (strategy *Registration) Authorize(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.authorizer) || utils.IsNull(strategy.readiness) || utils.IsNull(strategy.accounts) || utils.IsNull(strategy.receipts) || utils.IsNull(strategy.foundation) || utils.IsNull(strategy.events) {
		return corepipeline.Fail[dto.CreateResult](authorization.ErrUnavailable)
	}
	if err := strategy.authorizer.Require(ctx, authconstants.AccountCreate); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	if err := strategy.readiness.Require(ctx, flow.Actor.TenantID); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	return corepipeline.Next[dto.CreateResult]()
}
