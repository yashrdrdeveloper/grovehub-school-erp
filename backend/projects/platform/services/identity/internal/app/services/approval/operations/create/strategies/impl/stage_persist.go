package impl

import (
	"context"

	coreid "grovehub/libs/core/id"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/constants"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (strategy *Creation) Persist(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.repository) || utils.IsNull(strategy.steps) || utils.IsNull(strategy.events) {
		return corepipeline.Fail[entity.ApprovalRequest](authorization.ErrUnavailable)
	}

	now, err := strategy.repository.Now(ctx)
	if err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	id, err := coreid.NewUUIDv7()
	if err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	created := entity.ApprovalRequest{
		RequestID: id, TenantID: flow.Actor.TenantID, PolicyID: flow.Policy.PolicyID,
		RequesterID: flow.Actor.AccountID, RequestType: flow.RequestType, Payload: flow.Payload,
		PayloadSHA256: flow.Digest, Reason: flow.Reason, IdempotencyKey: flow.IdempotencyKey,
		Status: kind.Pending, CurrentStep: 1, StepCount: len(flow.Policy.Steps), Version: 1,
		ExpiresAt: now.Add(constants.RequestLifetime), CreatedAt: now, UpdatedAt: now,
	}
	if err := strategy.repository.Insert(ctx, created); err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	for _, step := range flow.Policy.Steps {
		if err := strategy.steps.Insert(ctx, entity.ApprovalRequestStep{TenantID: created.TenantID, RequestID: created.RequestID, StepNumber: step.Number, RequiredPermissionCode: string(step.Permission), RequiredRoleID: step.RoleID}); err != nil {
			return corepipeline.Fail[entity.ApprovalRequest](err)
		}
	}
	if err := strategy.events.Record(ctx, eventconstants.Created, nil, created); err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	return corepipeline.Return(created, true)
}
