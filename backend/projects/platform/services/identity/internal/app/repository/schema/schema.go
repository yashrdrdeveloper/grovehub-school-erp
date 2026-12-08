package schema

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/schema/constants"
)

// Check is a read-only readiness check; the composition root owns its deadline.
// Full schema/index/constraint parity is an integration verification gate.
func Check(ctx context.Context, db *gorm.DB) error {
	if utils.IsNull(ctx) || utils.IsNull(db) {
		return constants.ErrRequired
	}
	for _, table := range []string{
		constants.AccountsTable,
		constants.PasswordCredentialsTable,
		constants.SessionsTable,
		constants.PasswordTokensTable,
		constants.InvitationsTable,
		constants.FeaturesTable,
		constants.PermissionsTable,
		constants.TenantFeaturesTable,
		constants.RolesTable,
		constants.RolePersonasTable,
		constants.RolePermissionsTable,
		constants.AccountRolesTable,
		constants.ApprovalPoliciesTable,
		constants.ApprovalPolicyStepsTable,
		constants.ApprovalRequestsTable,
		constants.ApprovalRequestStepsTable,
		constants.ApprovalDecisionsTable,
		constants.TenantRBACProvisionReceiptsTable,
		constants.ApprovalPolicyReceiptsTable,
		constants.RegistrationReceiptsTable,
		constants.ProjectPermissionProvisionReceiptsTable,
	} {
		var exists bool
		if err := db.WithContext(ctx).Raw(constants.ExistsQuery, table).Scan(&exists).Error; err != nil {
			return fmt.Errorf(constants.RequiredTableCheckErrorFormat, constants.ErrRequired, table, err)
		}
		if !exists {
			return fmt.Errorf(constants.MissingRequiredTableErrorFormat, constants.ErrRequired, table)
		}
	}
	return nil
}
