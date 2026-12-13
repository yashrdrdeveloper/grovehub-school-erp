package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	repo "grovehub/services/identity/internal/app/repository/role"
)

// Snapshot reads a consistent role and grant projection within the caller's transaction.
func Snapshot(ctx context.Context, repository repo.Repository, tenantID string, roleID string) (approvaldto.ResourceSnapshot, error) {
	detail, err := repository.FindByID(ctx, tenantID, roleID)
	if err != nil {
		return approvaldto.ResourceSnapshot{}, err
	}
	grants, err := repository.Permissions(ctx, tenantID, roleID)
	if err != nil {
		return approvaldto.ResourceSnapshot{}, err
	}
	if utils.IsNotEqual(detail.Role.TenantID, tenantID) || utils.IsNotEqual(detail.Role.RoleID, roleID) || utils.IsNotEqual(grants.RoleID, roleID) || utils.IsNotEqual(detail.Role.Version, grants.Version) {
		return approvaldto.ResourceSnapshot{}, repo.ErrVersionConflict
	}
	return approvaldto.ResourceSnapshot{ID: roleID, Version: detail.Role.Version, Role: &approvaldto.RoleSnapshot{Name: detail.Role.Name, Description: detail.Role.Description, Status: detail.Role.Status, Personas: append([]authconstants.PersonaCode{}, detail.Personas...), Permissions: append([]authconstants.PermissionCode{}, grants.Codes...)}}, nil
}
