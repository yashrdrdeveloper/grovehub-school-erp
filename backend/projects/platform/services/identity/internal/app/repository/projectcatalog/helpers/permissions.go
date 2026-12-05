package helpers

import (
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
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
func RequireFirstGrant(db *gorm.DB, tenantID string, ids []string) error {
	for _, id := range ids {
		var exists bool
		if err := db.Raw(constants.ExistingGrant, tenantID, id).Scan(&exists).Error; err != nil {
			return err
		}
		if exists {
			return projectcatalog.ErrConflict
		}
	}
	return nil
}
