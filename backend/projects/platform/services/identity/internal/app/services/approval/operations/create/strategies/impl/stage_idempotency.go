package impl

import (
	"context"
	"errors"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (strategy *Creation) Idempotency(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.repository) {
		return corepipeline.Fail[entity.ApprovalRequest](authorization.ErrUnavailable)
	}

	existing, err := strategy.repository.FindByKey(ctx, flow.Actor.TenantID, flow.Actor.AccountID, flow.IdempotencyKey)
	if err == nil {
		if utils.IsNotEqual(existing.RequestType, flow.RequestType) || utils.IsNotEqual(existing.PayloadSHA256, flow.Digest) || utils.IsNotEqual(existing.Reason, flow.Reason) {
			return corepipeline.Fail[entity.ApprovalRequest](repo.ErrConflict)
		}
		if _, err := helpers.NormalizeIntent(existing); err != nil {
			return corepipeline.Fail[entity.ApprovalRequest](err)
		}
		return corepipeline.Return(existing, false)
	}
	if !errors.Is(err, repo.ErrNotFound) {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	return corepipeline.Next[entity.ApprovalRequest]()
}
