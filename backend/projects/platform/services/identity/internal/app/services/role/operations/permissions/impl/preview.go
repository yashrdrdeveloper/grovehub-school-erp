package impl

import (
	"context"
	"slices"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	roledto "grovehub/services/identity/internal/app/dto/role"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
	permissionhelpers "grovehub/services/identity/internal/app/services/role/operations/permissions/helpers"
	"grovehub/services/identity/internal/app/services/security/principal"
	rolevalidator "grovehub/services/identity/internal/app/validators/role"
)

func (service *Operation) PreviewPermissions(ctx context.Context, roleID string, request roledto.PreviewPermissions) (roledto.PermissionPreview, error) {
	if utils.IsNull(ctx) {
		return roledto.PermissionPreview{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return roledto.PermissionPreview{}, err
	}
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.authorizer) {
		return roledto.PermissionPreview{}, authorization.ErrUnavailable
	}
	effective, err := service.authorizer.Effective(ctx)
	if err != nil {
		return roledto.PermissionPreview{}, err
	}
	if !slices.Contains(effective, permission.RolePermissionManage) {
		return roledto.PermissionPreview{}, authorization.ErrForbidden
	}
	roleID, err = rolevalidator.NormalizeID(roleID)
	if err != nil {
		return roledto.PermissionPreview{}, err
	}
	if err := permissionhelpers.ValidatePreview(request); err != nil {
		return roledto.PermissionPreview{}, err
	}
	set, err := service.repository.Permissions(ctx, actor.TenantID, roleID)
	if err != nil {
		return roledto.PermissionPreview{}, err
	}
	if utils.IsNotEqual(set.Version, request.Version) {
		return roledto.PermissionPreview{}, rolerepo.ErrVersionConflict
	}
	change, err := delegation.Preview(effective, set.Codes, request.Codes)
	if err != nil {
		return roledto.PermissionPreview{}, err
	}
	return roledto.PermissionPreview{
		RoleID: set.RoleID, Version: set.Version, Added: change.Added, Removed: change.Removed,
		ApprovalRequired: len(change.Added)+len(change.Removed) > 0,
	}, nil
}
