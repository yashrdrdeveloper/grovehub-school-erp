package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
	repo "grovehub/services/identity/internal/app/repository/role"
)

// Snapshot reads a consistent role and grant projection within the caller's transaction.
func Snapshot(ctx context.Context, repository repo.Repository, tenantID string, roleID string) (changed.Snapshot, error) {
	detail, err := repository.FindByID(ctx, tenantID, roleID)
	if err != nil {
		return changed.Snapshot{}, err
	}
	grants, err := repository.Permissions(ctx, tenantID, roleID)
	if err != nil {
		return changed.Snapshot{}, err
	}
	if utils.IsNotEqual(detail.Role.TenantID, tenantID) || utils.IsNotEqual(detail.Role.RoleID, roleID) || utils.IsNotEqual(grants.RoleID, roleID) || utils.IsNotEqual(detail.Role.Version, grants.Version) {
		return changed.Snapshot{}, repo.ErrVersionConflict
	}
	return changed.Snapshot{ID: roleID, Version: detail.Role.Version, Role: &changed.Role{Name: detail.Role.Name, Description: detail.Role.Description, Status: detail.Role.Status, Personas: append([]authconstants.PersonaCode{}, detail.Personas...), Permissions: append([]authconstants.PermissionCode{}, grants.Codes...)}}, nil
}
