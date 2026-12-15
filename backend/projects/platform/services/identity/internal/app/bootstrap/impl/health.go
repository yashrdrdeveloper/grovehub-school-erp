package impl

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	readinessconstants "grovehub/services/identity/internal/app/bootstrap/constants"
)

// Check is a read-only readiness check; the composition root owns its deadline.
// Full schema/index/constraint parity is an integration verification gate.
func checkSchema(ctx context.Context, db *gorm.DB) error {
	if utils.IsNull(ctx) || utils.IsNull(db) {
		return readinessconstants.ErrRequired
	}
	for _, table := range []string{
		readinessconstants.AccountsTable,
		readinessconstants.PasswordCredentialsTable,
		readinessconstants.SessionsTable,
		readinessconstants.PasswordTokensTable,
		readinessconstants.InvitationsTable,
		readinessconstants.FeaturesTable,
		readinessconstants.PermissionsTable,
		readinessconstants.TenantFeaturesTable,
		readinessconstants.RolesTable,
		readinessconstants.RolePersonasTable,
		readinessconstants.RolePermissionsTable,
		readinessconstants.AccountRolesTable,
		readinessconstants.ApprovalPoliciesTable,
		readinessconstants.ApprovalPolicyStepsTable,
		readinessconstants.ApprovalRequestsTable,
		readinessconstants.ApprovalRequestStepsTable,
		readinessconstants.ApprovalDecisionsTable,
		readinessconstants.TenantRBACProvisionReceiptsTable,
		readinessconstants.ApprovalPolicyReceiptsTable,
		readinessconstants.RegistrationReceiptsTable,
		readinessconstants.ProjectPermissionProvisionReceiptsTable,
	} {
		var exists bool
		if err := db.WithContext(ctx).Raw(readinessconstants.SchemaExistsQuery, table).Scan(&exists).Error; err != nil {
			return fmt.Errorf(readinessconstants.RequiredTableCheckErrorFormat, readinessconstants.ErrRequired, table, err)
		}
		if !exists {
			return fmt.Errorf(readinessconstants.MissingRequiredTableErrorFormat, readinessconstants.ErrRequired, table)
		}
	}
	return nil
}
