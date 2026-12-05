package helpers

import (
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
)

// RecordFirstGrants persists a unique provisioning receipt before each grant.
// The caller must hold the tenant lock and use its transaction.
func RecordFirstGrants(db *gorm.DB, request projectcatalog.ProvisionRequest, projectID string, roleID string, execution scope.Execution, generation int64, ids []string) error {
	for _, id := range ids {
		receipt := db.Exec(constants.InsertProvisionReceipt, request.TenantID, projectID, id,
			request.AccountID, roleID, execution.WorkloadID, request.AccountVersion, generation)
		if receipt.Error != nil {
			return receipt.Error
		}
		if utils.IsNotEqual(receipt.RowsAffected, 1) {
			return projectcatalog.ErrConflict
		}
		if err := db.Exec(constants.InsertProvisionGrant, request.TenantID, roleID, id).Error; err != nil {
			return err
		}
	}
	return nil
}

// AssignDelegationRole creates the secondary assignment and advances the account version.
func AssignDelegationRole(db *gorm.DB, request projectcatalog.ProvisionRequest, roleID string) error {
	if err := db.Exec(constants.InsertProvisionAssignment, request.TenantID, request.AccountID, roleID).Error; err != nil {
		return err
	}
	advance := db.Exec(constants.AdvanceProvisionAccount, request.TenantID, request.AccountID, request.AccountVersion)
	if advance.Error != nil {
		return advance.Error
	}
	if utils.IsNotEqual(advance.RowsAffected, 1) {
		return projectcatalog.ErrConflict
	}
	return nil
}
