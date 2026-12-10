package validate

import (
	"context"

	"grovehub/libs/core/utils"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func Reviewer(ctx context.Context, snapshots authrepo.Repository, actor principal.Principal, step repo.Step) error {
	if utils.IsNull(ctx) || utils.IsNull(snapshots) {
		return authorization.ErrUnavailable
	}

	snapshot, err := snapshots.LoadSnapshot(ctx, actor.TenantID, actor.AccountID)
	if err != nil {
		return err
	}
	if utils.IsNotNull(step.RoleID) {
		// Require the named active role itself to carry the step permission.
		roles := snapshot.Roles
		snapshot.Roles = nil
		for _, role := range roles {
			if utils.IsEqual(role.RoleID, *step.RoleID) {
				snapshot.Roles = append(snapshot.Roles, role)
			}
		}
	}
	if !evaluate.AllowedFor(actor.AccountID, actor.TenantID, step.Permission, snapshot) {
		return authorization.ErrForbidden
	}
	return nil
}
