package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/authorization"
	policyvalidation "grovehub/services/identity/internal/app/validators/approval/helpers"
)

func (strategy *Creation) ResolvePolicy(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.repository) {
		return corepipeline.Fail[entity.ApprovalRequest](authorization.ErrUnavailable)
	}

	policy, err := strategy.repository.ActivePolicy(ctx, flow.Actor.TenantID, flow.RequestType)
	if err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	if err := policyvalidation.ValidatePolicy(policy); err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	flow.Policy = policy
	return corepipeline.Next[entity.ApprovalRequest]()
}
