package constants

import "errors"

var ErrRequired = errors.New("identity schema migrations required")

const ExistsQuery = "SELECT to_regclass(?) IS NOT NULL"

// Tables enumerates the live Identity tables, including durable receipts.
// Retired Audit journals are intentionally not runtime dependencies.
func Tables() []string {
	return []string{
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
		"identity.tenant_rbac_provision_receipts",
		"identity.approval_policy_receipts",
		"identity.registration_receipts",
		"identity.project_permission_provision_receipts",
	}
}
