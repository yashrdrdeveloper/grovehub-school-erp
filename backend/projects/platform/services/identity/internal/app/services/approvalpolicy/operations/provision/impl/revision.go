package impl

import (
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	queries "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/constants/query"
	"grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/helpers"
	policyvalidation "grovehub/services/identity/internal/app/validators/approval/helpers"
)

func requireRevision(db *gorm.DB, tenantID string, revision approvalpolicy.Activated) error {
	var active approvalpolicy.Activated
	result := db.Raw(queries.ActiveRevision, tenantID, revision.Type).Scan(&active)
	if result.Error != nil {
		return result.Error
	}
	if utils.IsNotEqual(result.RowsAffected, 1) || utils.IsNotEqual(active, revision) {
		return approvalpolicy.ErrNotReady
	}
	policy := approval.Policy{PolicyID: active.PolicyID}
	if err := db.Raw(queries.ActiveSteps, tenantID, active.PolicyID).Scan(&policy.Steps).Error; err != nil {
		return err
	}
	if err := policyvalidation.ValidatePolicy(policy); err != nil {
		return approvalpolicy.ErrNotReady
	}
	for _, step := range policy.Steps {
		known, sufficient, err := helpers.ReviewerEligibility(db, tenantID, step.Permission, step.RoleID)
		if err != nil {
			return err
		}
		if !known || !sufficient {
			return approvalpolicy.ErrNotReady
		}
	}
	return nil
}
