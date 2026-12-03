package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/transition"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Runner struct {
	repository repo.Repository
	locker     authority.Locker
}

var _ transition.Runner = (*Runner)(nil)

func New(repository repo.Repository, locker authority.Locker) transition.Runner {
	return &Runner{repository: repository, locker: locker}
}

func (runner *Runner) Run(ctx context.Context, requestID string, mutation transition.Mutation) (entity.ApprovalRequest, error) {
	if utils.IsNull(ctx) {
		return entity.ApprovalRequest{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if utils.IsNull(runner) || utils.IsNull(runner.repository) || utils.IsNull(runner.locker) || utils.IsNull(mutation) {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	id, err := helpers.NormalizeID(requestID)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}

	var updated entity.ApprovalRequest
	err = runner.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		current, err := runner.repository.Lock(tx, actor.TenantID, id)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(current.TenantID, actor.TenantID) || utils.IsNotEqual(current.RequestID, id) {
			return authorization.ErrForbidden
		}
		updated, err = mutation(tx, actor, current)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(updated.TenantID, current.TenantID) || utils.IsNotEqual(updated.RequestID, current.RequestID) {
			return authorization.ErrForbidden
		}
		return runner.repository.Advance(tx, current, updated)
	})
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return updated, nil
}
