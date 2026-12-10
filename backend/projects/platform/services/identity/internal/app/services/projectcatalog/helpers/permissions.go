package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
)

// ProjectPermissionCodes rejects permission codes owned by another project.
func ProjectPermissionCodes(projectID string, request projectcatalog.ProvisionRequest) ([]authconstants.PermissionCode, error) {
	codes := make([]authconstants.PermissionCode, 0, len(request.Permissions))
	for _, code := range request.Permissions {
		if utils.IsNotEqual(authhelpers.ProjectCodeOwner(code), projectID) {
			return nil, scope.ErrDenied
		}
		codes = append(codes, authconstants.PermissionCode(code))
	}
	return codes, nil
}

// RequireFirstGrant rejects permissions already granted in the tenant.
func RequireFirstGrant(ctx context.Context, tenantID string, ids []string, grants rolepermissionrepo.ProvisioningRepository) error {
	for _, id := range ids {
		exists, err := grants.Exists(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if exists {
			return projectcatalog.ErrConflict
		}
	}
	return nil
}
