package helpers

import (
	"encoding/json"

	"gorm.io/gorm"

	coreid "grovehub/libs/core/id"
	"grovehub/services/identity/internal/app/repository/rbacprovision"
	"grovehub/services/identity/internal/app/repository/rbacprovision/constants"
)

// WriteReceipt records the result in the same transaction as the provisioned roles.
func WriteReceipt(db *gorm.DB, m rbacprovision.Manifest, operator string, digest string, roleID string, permissionCount int) (rbacprovision.Result, error) {
	receiptID, err := coreid.NewUUIDv7()
	if err != nil {
		return rbacprovision.Result{}, err
	}
	result := rbacprovision.Result{ReceiptID: receiptID, RoleID: roleID, Administrators: len(m.Administrators), Permissions: permissionCount}
	payload, err := json.Marshal(result)
	if err != nil {
		return rbacprovision.Result{}, err
	}
	if err := db.Exec(constants.Receipt, receiptID, m.TenantID, operator, digest, string(payload)).Error; err != nil {
		return rbacprovision.Result{}, err
	}
	return result, nil
}
