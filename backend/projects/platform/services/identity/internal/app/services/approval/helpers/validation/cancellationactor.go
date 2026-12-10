package validate

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/operations/state"
	"grovehub/services/identity/internal/app/services/authorization"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// CancellationActor requires the original requester and an active, matching authority snapshot.
func CancellationActor(ctx context.Context, snapshots authrepo.Repository, actor principal.Principal, current entity.ApprovalRequest) error {
	if utils.IsNotEqual(current.RequesterID, actor.AccountID) {
		return state.ErrForbidden
	}
	snapshot, err := snapshots.LoadSnapshot(ctx, actor.TenantID, actor.AccountID)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(snapshot.Status, domainconstants.Active) || utils.IsNotEqual(snapshot.AccountID, actor.AccountID) || utils.IsNotEqual(snapshot.TenantID, actor.TenantID) {
		return authorization.ErrForbidden
	}
	return nil
}
