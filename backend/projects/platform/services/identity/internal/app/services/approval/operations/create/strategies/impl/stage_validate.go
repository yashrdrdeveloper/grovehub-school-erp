package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (strategy *Creation) Validate(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(flow.Validate) {
		return corepipeline.Fail[entity.ApprovalRequest](authorization.ErrUnavailable)
	}

	if err := flow.Validate(ctx); err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	return corepipeline.Next[entity.ApprovalRequest]()
}
