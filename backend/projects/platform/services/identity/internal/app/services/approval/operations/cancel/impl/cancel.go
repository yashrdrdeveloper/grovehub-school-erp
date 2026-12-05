package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approval"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/cancel"
	"grovehub/services/identity/internal/app/services/approval/operations/state"
	"grovehub/services/identity/internal/app/services/approval/operations/transition"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	repository repo.Repository
	transition transition.Runner
	snapshots  authrepo.Repository
}

var _ cancel.Operation = (*Operation)(nil)

func New(repository repo.Repository, runner transition.Runner, snapshots authrepo.Repository) cancel.Operation {
	return &Operation{repository: repository, transition: runner, snapshots: snapshots}
}

func (operation *Operation) available() bool {
	return utils.IsNotNull(operation) && utils.IsNotNull(operation.repository) &&
		utils.IsNotNull(operation.transition) && utils.IsNotNull(operation.snapshots)
}

func (operation *Operation) Cancel(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error) {
	if utils.IsNull(ctx) {
		return entity.ApprovalRequest{}, principal.ErrAuthenticationRequired
	}
	_, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if !operation.available() {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return operation.transition.Run(ctx, requestID, func(tx context.Context, actor principal.Principal, current entity.ApprovalRequest) (entity.ApprovalRequest, error) {
		if err := validate.CancellationActor(tx, operation.snapshots, actor, current); err != nil {
			return entity.ApprovalRequest{}, err
		}
		now, err := operation.repository.Now(tx)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		next, err := state.Cancel(helpers.Snapshot(current), state.Actor{TenantID: actor.TenantID, AccountID: actor.AccountID}, version, now)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		return helpers.Advance(current, next, now), nil
	})
}
