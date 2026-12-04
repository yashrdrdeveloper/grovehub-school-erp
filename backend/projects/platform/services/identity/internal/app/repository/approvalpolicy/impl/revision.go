package impl

import (
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/approvalpolicy/constants"
	approvalhelpers "grovehub/services/identity/internal/app/services/approval/helpers"
)

func requireRevision(db *gorm.DB, tenantID string, revision approvalpolicy.Activated) error {
	var active approvalpolicy.Activated
	result := db.Raw(constants.ActiveRevision, tenantID, revision.Type).Scan(&active)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 || utils.IsNotEqual(active, revision) {
		return approvalpolicy.ErrNotReady
	}
	policy := approval.Policy{PolicyID: active.PolicyID}
	if err := db.Raw(constants.ActiveSteps, tenantID, active.PolicyID).Scan(&policy.Steps).Error; err != nil {
		return err
	}
	if err := approvalhelpers.ValidatePolicy(policy); err != nil {
		return approvalpolicy.ErrNotReady
	}
	for _, step := range policy.Steps {
		definition, known := permission.Find(step.Permission)
		if !known {
			return approvalpolicy.ErrNotReady
		}
		var count int64
		if err := db.Raw(constants.Eligible, tenantID, step.Permission, definition.Feature, definition.Feature, step.RoleID, step.RoleID).Scan(&count).Error; err != nil {
			return err
		}
		if count < kind.MinEligibleReviewers {
			return approvalpolicy.ErrNotReady
		}
	}
	return nil
}
