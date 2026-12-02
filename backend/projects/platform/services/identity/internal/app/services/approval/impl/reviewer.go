package impl

import (
	"context"

	"grovehub/libs/core/utils"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (service *Service) requireReviewer(ctx context.Context, actor principal.Principal, step repo.Step) error {
	snapshot, err := service.snapshots.LoadSnapshot(ctx, actor.TenantID, actor.AccountID)
	if err != nil {
		return err
	}
	if step.RoleID != nil {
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
