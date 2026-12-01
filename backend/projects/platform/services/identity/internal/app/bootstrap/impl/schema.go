package impl

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"grovehub/services/identity/internal/app/bootstrap/constants"
)

// checkSchema is a bounded, read-only startup check, not a migration runner.
// Column, constraint and index parity are verified separately.
func checkSchema(ctx context.Context, db *gorm.DB) error {
	for _, table := range []string{
		"identity.accounts",
		"identity.password_credentials",
		"identity.sessions",
		"identity.password_tokens",
		"identity.invitations",
		"identity.features",
		"identity.permissions",
		"identity.tenant_features",
		"identity.roles",
		"identity.role_personas",
		"identity.role_permissions",
		"identity.account_roles",
		"identity.approval_policies",
		"identity.approval_policy_steps",
		"identity.approval_requests",
		"identity.approval_request_steps",
		"identity.approval_decisions",
	} {
		var exists bool
		if err := db.WithContext(ctx).Raw("SELECT to_regclass(?) IS NOT NULL", table).Scan(&exists).Error; err != nil {
			return fmt.Errorf("%w: %s: %w", constants.ErrSchemaRequired, table, err)
		}
		if !exists {
			return fmt.Errorf("%w: %s", constants.ErrSchemaRequired, table)
		}
	}
	return nil
}
