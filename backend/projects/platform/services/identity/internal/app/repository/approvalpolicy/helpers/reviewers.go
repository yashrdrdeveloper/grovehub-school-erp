package helpers

import (
	"gorm.io/gorm"

	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/repository/approvalpolicy/constants"
)

// ReviewerEligibility reports whether the permission is registered and has
// enough eligible reviewers. It does not guarantee per-request liveness.
func ReviewerEligibility(db *gorm.DB, tenantID string, code permission.Code, roleID *string) (known bool, sufficient bool, err error) {
	definition, known := permission.Find(code)
	if !known {
		return false, false, nil
	}

	var count int64
	if err := db.Raw(constants.Eligible, tenantID, code, definition.Feature, definition.Feature, roleID, roleID).Scan(&count).Error; err != nil {
		return true, false, err
	}

	return true, count >= kind.MinEligibleReviewers, nil
}
