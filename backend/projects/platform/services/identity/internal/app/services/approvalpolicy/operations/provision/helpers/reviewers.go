package helpers

import (
	"gorm.io/gorm"

	kind "grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	queries "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/constants/query"
)

// ReviewerEligibility reports whether the permission is registered and has
// enough eligible reviewers. It does not guarantee per-request liveness.
func ReviewerEligibility(db *gorm.DB, tenantID string, code authconstants.PermissionCode, roleID *string) (known bool, sufficient bool, err error) {
	definition, known := authhelpers.FindPermission(code)
	if !known {
		return false, false, nil
	}

	var count int64
	if err := db.Raw(queries.Eligible, tenantID, code, definition.Feature, definition.Feature, roleID, roleID).Scan(&count).Error; err != nil {
		return true, false, err
	}

	return true, count >= kind.MinEligibleReviewers, nil
}
