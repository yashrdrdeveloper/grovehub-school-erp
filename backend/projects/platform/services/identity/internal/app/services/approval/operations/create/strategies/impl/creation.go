package impl

import (
	"context"
	"errors"

	coreid "grovehub/libs/core/id"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/approval/constants"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
	"grovehub/services/identity/internal/app/services/approval/operations/create/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Strategy
type Creation struct {
	repository repo.Repository
	authorizer authorization.Service
}

var _ strategies.Creation = (*Creation)(nil)

func New(repository repo.Repository, authorizer authorization.Service) strategies.Creation {
	return &Creation{repository: repository, authorizer: authorizer}
}

func (strategy *Creation) Authorize(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.authorizer) {
		return corepipeline.Fail[entity.ApprovalRequest](authorization.ErrUnavailable)
	}

	if err := strategy.authorizer.Require(ctx, flow.Permission); err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	return corepipeline.Next[entity.ApprovalRequest]()
}

func (strategy *Creation) Idempotency(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.repository) {
		return corepipeline.Fail[entity.ApprovalRequest](authorization.ErrUnavailable)
	}

	existing, err := strategy.repository.FindByKey(ctx, flow.Actor.TenantID, flow.Actor.AccountID, flow.IdempotencyKey)
	if err == nil {
		if utils.IsNotEqual(existing.RequestType, flow.RequestType) || utils.IsNotEqual(existing.PayloadSHA256, flow.Digest) || utils.IsNotEqual(existing.Reason, flow.Reason) {
			return corepipeline.Fail[entity.ApprovalRequest](repo.ErrConflict)
		}
		if err := helpers.VerifyIntent(existing); err != nil {
			return corepipeline.Fail[entity.ApprovalRequest](err)
		}
		return corepipeline.Return(existing, false)
	}
	if !errors.Is(err, repo.ErrNotFound) {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	return corepipeline.Next[entity.ApprovalRequest]()
}

func (strategy *Creation) Validate(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(flow.Validate) {
		return corepipeline.Fail[entity.ApprovalRequest](authorization.ErrUnavailable)
	}

	if err := flow.Validate(ctx); err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	return corepipeline.Next[entity.ApprovalRequest]()
}

func (strategy *Creation) ResolvePolicy(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.repository) {
		return corepipeline.Fail[entity.ApprovalRequest](authorization.ErrUnavailable)
	}

	policy, err := strategy.repository.ActivePolicy(ctx, flow.Actor.TenantID, flow.RequestType)
	if err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	if err := helpers.ValidatePolicy(policy); err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	flow.Policy = policy
	return corepipeline.Next[entity.ApprovalRequest]()
}

func (strategy *Creation) Persist(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.repository) {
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
	if err := strategy.repository.Insert(ctx, created, flow.Policy.Steps); err != nil {
		return corepipeline.Fail[entity.ApprovalRequest](err)
	}
	return corepipeline.Return(created, true)
}
