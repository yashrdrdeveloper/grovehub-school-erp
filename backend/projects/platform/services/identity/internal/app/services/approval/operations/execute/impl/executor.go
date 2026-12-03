package impl

import (
	"context"
	"errors"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/resource"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/execute"
	"grovehub/services/identity/internal/app/services/approval/operations/execute/internal/reviewers"
	reviewerimpl "grovehub/services/identity/internal/app/services/approval/operations/execute/internal/reviewers/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/execute/internal/snapshot"
	snapshotimpl "grovehub/services/identity/internal/app/services/approval/operations/execute/internal/snapshot/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/execute/internal/strategies"
	strategyimpl "grovehub/services/identity/internal/app/services/approval/operations/execute/internal/strategies/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/state"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Executor struct {
	repository repo.Repository
	locker     authority.Locker
	guard      authority.Guard
	readiness  approvalpolicy.Readiness
	strategy   strategies.Effect
	snapshot   snapshot.Reader
	reviewers  reviewers.Validator
	audit      resource.Recorder
}

var _ approval.Executor = (*Executor)(nil)

// New constructs the transactional effect executor. HTTP callers must use the tenant cutover gate.
func New(repository repo.Repository, locker authority.Locker, guard authority.Guard, readiness approvalpolicy.Readiness, authorizer authorization.Service, snapshots authrepo.Repository, accounts accountrepo.Reader, roles rolerepo.Repository, assignments accountrole.Repository, effects execute.Effects) *Executor {
	return &Executor{
		repository: repository,
		locker:     locker,
		guard:      guard,
		readiness:  readiness,
		strategy:   strategyimpl.New(authorizer, accounts, roles, assignments, effects),
		snapshot:   snapshotimpl.New(roles, assignments),
		reviewers:  reviewerimpl.New(repository, snapshots),
		audit:      effects.Audit,
	}
}

func (executor *Executor) available() bool {
	return utils.IsNotNull(executor) && utils.IsNotNull(executor.repository) && utils.IsNotNull(executor.locker) &&
		utils.IsNotNull(executor.strategy) && utils.IsNotNull(executor.snapshot) && utils.IsNotNull(executor.reviewers) &&
		utils.IsNotNull(executor.guard) && utils.IsNotNull(executor.readiness) && utils.IsNotNull(executor.audit)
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
	id, err := helpers.NormalizeID(requestID)
	if err != nil || version < 1 {
		return entity.ApprovalRequest{}, repo.ErrInvalid
	}
	var updated entity.ApprovalRequest
	err = executor.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		current, err := executor.repository.Lock(tx, actor.TenantID, id)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(current.TenantID, actor.TenantID) || utils.IsNotEqual(current.RequestID, id) || utils.IsNotEqual(current.RequesterID, actor.AccountID) {
			return state.ErrForbidden
		}
		if err := helpers.VerifyIntent(current); err != nil {
			return err
		}
		// An already-applied request is a receipt, not a second mutation.
		if utils.IsEqual(current.Status, kind.Applied) {
			updated = current
			return nil
		}
		now, err := executor.repository.Now(tx)
		if err != nil {
			return err
		}
		next, err := state.EffectResult(helpers.Snapshot(current), version, kind.Applied, now)
		if errors.Is(err, state.ErrExpired) {
			expired, err := state.Expire(helpers.Snapshot(current), version, now)
			if err != nil {
				return err
			}
			updated = helpers.Advance(current, expired, now)
			return executor.repository.Advance(tx, current, updated)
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
			return executor.repository.Advance(tx, current, updated)
		}
		if err != nil {
			return err
		}
		if utils.IsNull(apply) {
			return authorization.ErrUnavailable
		}
		return executor.guard.Run(tx, actor.TenantID, func(effectCtx context.Context) error {
			effectCtx = coreevents.WithCausationID(effectCtx, current.RequestID)
			before, err := executor.snapshot.Read(effectCtx, current)
			if err != nil {
				return err
			}
			if err := apply(effectCtx); err != nil {
				return err
			}
			after, err := executor.snapshot.Read(effectCtx, current)
			if err != nil {
				return err
			}
			finished, err := executor.repository.Now(effectCtx)
			if err != nil {
				return err
			}
			// Never commit an effect after its approval deadline.
			next, err = state.EffectResult(helpers.Snapshot(current), version, kind.Applied, finished)
			if err != nil {
				return err
			}
			if err := executor.audit.Record(effectCtx, current, before, after, finished); err != nil {
				return err
			}
			updated = helpers.Advance(current, next, finished)
			return executor.repository.Advance(effectCtx, current, updated)
		})
	})
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return updated, nil
}
