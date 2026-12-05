package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
)

func (strategy *Registration) ResolvePerson(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.foundation) {
		return corepipeline.Fail[dto.CreateResult](authorization.ErrUnavailable)
	}
	if err := resolvePerson(ctx, strategy.foundation, flow); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	return corepipeline.Next[dto.CreateResult]()
}
