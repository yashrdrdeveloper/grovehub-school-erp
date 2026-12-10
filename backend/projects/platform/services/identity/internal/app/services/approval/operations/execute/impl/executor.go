package impl

import (
	"context"
	"errors"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	approvalproducer "grovehub/services/identity/internal/app/events/producers/approval"
	"grovehub/services/identity/internal/app/events/producers/resource"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/execute/internal/reviewers"
	"grovehub/services/identity/internal/app/services/approval/operations/execute/internal/snapshot"
	"grovehub/services/identity/internal/app/services/approval/operations/execute/internal/strategies"
	"grovehub/services/identity/internal/app/services/approval/operations/state"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/approval"
)

// @Service
type Executor struct {
	repository repo.Repository
	locker     authority.Locker
	guard      authority.Guard
	readiness  approvalpolicy.Readiness
	strategy   strategies.Effect
	snapshot   snapshot.Reader
	reviewers  reviewers.Validator
	audit      resource.Recorder
	events     approvalproducer.Recorder
	validator  validator.Validator
}

var _ approval.Executor = (*Executor)(nil)

// New constructs the transactional effect executor. HTTP callers must use the tenant cutover gate.
func New(repository repo.Repository, locker authority.Locker, guard authority.Guard, readiness approvalpolicy.Readiness, strategy strategies.Effect, reader snapshot.Reader, reviewer reviewers.Validator, audit resource.Recorder, events approvalproducer.Recorder, validation validator.Validator) approval.Executor {
	return &Executor{
		repository: repository,
		locker:     locker,
		guard:      guard,
		readiness:  readiness,
		strategy:   strategy,
		snapshot:   reader,
		reviewers:  reviewer,
		audit:      audit,
		events:     events,
		validator:  validation,
	}
}

func (executor *Executor) available() bool {
	return utils.IsNotNull(executor) && utils.IsNotNull(executor.repository) && utils.IsNotNull(executor.locker) &&
		utils.IsNotNull(executor.strategy) && utils.IsNotNull(executor.snapshot) && utils.IsNotNull(executor.reviewers) &&
		utils.IsNotNull(executor.guard) && utils.IsNotNull(executor.readiness) && utils.IsNotNull(executor.audit) && utils.IsNotNull(executor.events) && utils.IsNotNull(executor.validator)
}

func (executor *Executor) Execute(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error) {
	if utils.IsNull(ctx) {
		return entity.ApprovalRequest{}, principal.ErrAuthenticationRequired
	}

	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if !executor.available() {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	input, err := coreannotation.Process(dto.VersionRequest{Params: dto.ByID{RequestID: requestID}, RequestBody: dto.VersionBody{Version: version}}, executor.validator.VersionRules())
	if err != nil || version < 1 {
		return entity.ApprovalRequest{}, repo.ErrInvalid
	}
	id := input.Params.RequestID
	var updated entity.ApprovalRequest
	err = executor.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		current, err := executor.repository.Lock(tx, actor.TenantID, id)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(current.TenantID, actor.TenantID) || utils.IsNotEqual(current.RequestID, id) || utils.IsNotEqual(current.RequesterID, actor.AccountID) {
			return state.ErrForbidden
		}
		normalized, err := helpers.NormalizeIntent(current)
		if err != nil {
			return err
		}
		current = normalized
		// An already-applied request is a receipt, not a second mutation.
		if utils.IsEqual(current.Status, kind.Applied) {
			updated = current
			return nil
		}
		now, err := executor.repository.Now(tx)
		if err != nil {
			return err
		}
		_, err = state.EffectResult(helpers.Snapshot(current), version, kind.Applied, now)
		if errors.Is(err, state.ErrExpired) {
			expired, err := state.Expire(helpers.Snapshot(current), version, now)
			if err != nil {
				return err
			}
			updated = helpers.Advance(current, expired, now)
			if err := executor.repository.Advance(tx, current, updated); err != nil {
				return err
			}
			return executor.events.Record(tx, helpers.EventOperation(current, updated), &current, updated)
		}
		if err != nil {
			return err
		}
		if err := executor.readiness.Require(tx, actor.TenantID); err != nil {
			return err
		}
		if err := executor.reviewers.Validate(tx, current); err != nil {
			return err
		}
		// Preflight must be read-only. Only deterministic version conflicts
		// become STALE; all errors after writing must abort the outer tx.
		apply, err := executor.strategy.Prepare(tx, actor, current)
		if errors.Is(err, accountrepo.ErrVersionConflict) || errors.Is(err, rolerepo.ErrVersionConflict) || errors.Is(err, accountrole.ErrVersionConflict) {
			stale, err := state.EffectResult(helpers.Snapshot(current), version, kind.Stale, now)
			if err != nil {
				return err
			}
			updated = helpers.Advance(current, stale, now)
			if err := executor.repository.Advance(tx, current, updated); err != nil {
				return err
			}
			return executor.events.Record(tx, helpers.EventOperation(current, updated), &current, updated)
		}
		if err != nil {
			return err
		}
		if utils.IsNull(apply) {
			return authorization.ErrUnavailable
		}
		return executor.applyEffect(tx, actor.TenantID, current, version, apply, &updated)
	})
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return updated, nil
}
