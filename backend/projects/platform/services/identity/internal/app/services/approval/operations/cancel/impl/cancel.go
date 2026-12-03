package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/cancel"
	"grovehub/services/identity/internal/app/services/approval/operations/state"
	"grovehub/services/identity/internal/app/services/approval/operations/transition"
	transitionimpl "grovehub/services/identity/internal/app/services/approval/operations/transition/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	repository repo.Repository
	transition transition.Runner
	snapshots  authrepo.Repository
}

var _ cancel.Operation = (*Operation)(nil)

func New(repository repo.Repository, locker authority.Locker, snapshots authrepo.Repository) cancel.Operation {
	return &Operation{repository: repository, transition: transitionimpl.New(repository, locker), snapshots: snapshots}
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
		if utils.IsNotEqual(current.RequesterID, actor.AccountID) {
			return entity.ApprovalRequest{}, state.ErrForbidden
		}
		snapshot, err := operation.snapshots.LoadSnapshot(tx, actor.TenantID, actor.AccountID)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		if utils.IsNotEqual(snapshot.Status, entity.Active) || utils.IsNotEqual(snapshot.AccountID, actor.AccountID) || utils.IsNotEqual(snapshot.TenantID, actor.TenantID) {
			return entity.ApprovalRequest{}, authorization.ErrForbidden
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
