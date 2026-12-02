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
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	repository repo.Repository
	locker     authority.Locker
	snapshots  authrepo.Repository
}

var _ cancel.Operation = (*Operation)(nil)

func New(repository repo.Repository, locker authority.Locker, snapshots authrepo.Repository) cancel.Operation {
	return &Operation{repository: repository, locker: locker, snapshots: snapshots}
}

func (operation *Operation) available() bool {
	return operation.repository != nil && operation.locker != nil && operation.snapshots != nil
}


func (operation *Operation) Cancel(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error) {
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if !operation.available() {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	id, err := helpers.NormalizeID(requestID)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	var updated entity.ApprovalRequest
	err = operation.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		current, err := operation.repository.Lock(tx, actor.TenantID, id)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(current.RequesterID, actor.AccountID) {
			return state.ErrForbidden
		}
		snapshot, err := operation.snapshots.LoadSnapshot(tx, actor.TenantID, actor.AccountID)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(snapshot.Status, entity.Active) || utils.IsNotEqual(snapshot.AccountID, actor.AccountID) || utils.IsNotEqual(snapshot.TenantID, actor.TenantID) {
			return authorization.ErrForbidden
		}
		now, err := operation.repository.Now(tx)
		if err != nil {
			return err
		}
		next, err := state.Cancel(helpers.Snapshot(current), state.Actor{TenantID: actor.TenantID, AccountID: actor.AccountID}, version, now)
		if err != nil {
			return err
		}
		updated = helpers.Advance(current, next, now)
		return operation.repository.Advance(tx, current, updated)
	})
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return updated, nil
}
