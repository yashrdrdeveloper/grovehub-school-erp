package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (strategy *Creation) Authorize(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.authorizer) {
		return corepipeline.Fail[entity.ApprovalRequest](authorization.ErrUnavailable)
	}

	if err := strategy.authorizer.Require(ctx, flow.Permission); err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	return corepipeline.Next[entity.ApprovalRequest]()
}
