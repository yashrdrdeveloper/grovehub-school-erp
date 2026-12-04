package impl

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/approvalpolicy/constants"
)

func activate(db *gorm.DB, manifest approvalpolicy.Manifest, revision approvalpolicy.Revision) (approvalpolicy.Activated, error) {
	var version int64
	if err := db.Raw(constants.Version, manifest.TenantID, revision.Type).Scan(&version).Error; err != nil {
		return approvalpolicy.Activated{}, err
	}
	if utils.IsNotEqual(version, revision.ExpectedVersion) {
		return approvalpolicy.Activated{}, approvalpolicy.ErrConflict
	}
	for _, step := range revision.Steps {
		definition, known := permission.Find(step.Permission)
		if !known {
			return approvalpolicy.Activated{}, approvalpolicy.ErrInvalid
		}
		var count int64
		if err := db.Raw(constants.Eligible, manifest.TenantID, step.Permission, definition.Feature, definition.Feature, step.RoleID, step.RoleID).Scan(&count).Error; err != nil {
			return approvalpolicy.Activated{}, err
		}
		// Two accounts allow requester exclusion. Assignment requests can
		// still exclude a second beneficiary; this is not a liveness guarantee.
		if count < kind.MinEligibleReviewers {
			return approvalpolicy.Activated{}, approvalpolicy.ErrReviewers
		}
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return approvalpolicy.Activated{}, err
	}
	if err := db.Exec(constants.Deactivate, manifest.TenantID, revision.Type).Error; err != nil {
		return approvalpolicy.Activated{}, err
	}
	next := approvalpolicy.Activated{Type: revision.Type, PolicyID: id.String(), Version: version + 1}
	if err := db.Exec(constants.Insert, next.PolicyID, manifest.TenantID, next.Type, next.Version, manifest.AuthorID).Error; err != nil {
		return approvalpolicy.Activated{}, err
	}
	for index, step := range revision.Steps {
		if err := db.Exec(constants.InsertStep, manifest.TenantID, next.PolicyID, index+1, step.Permission, step.RoleID).Error; err != nil {
			return approvalpolicy.Activated{}, err
		}
	}
	return next, nil
}
