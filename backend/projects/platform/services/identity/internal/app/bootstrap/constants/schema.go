package constants

import "errors"

var ErrRequired = errors.New("identity schema migrations required")

const (
	RequiredTableCheckErrorFormat   = "%w: %s: %w"
	MissingRequiredTableErrorFormat = "%w: %s"
)

const (
	AccountsTable                           = "identity.accounts"
	PasswordCredentialsTable                = "identity.password_credentials"
	SessionsTable                           = "identity.sessions"
	PasswordTokensTable                     = "identity.password_tokens"
	InvitationsTable                        = "identity.invitations"
	FeaturesTable                           = "identity.features"
	PermissionsTable                        = "identity.permissions"
	TenantFeaturesTable                     = "identity.tenant_features"
	RolesTable                              = "identity.roles"
	RolePersonasTable                       = "identity.role_personas"
	RolePermissionsTable                    = "identity.role_permissions"
	AccountRolesTable                       = "identity.account_roles"
	ApprovalPoliciesTable                   = "identity.approval_policies"
	ApprovalPolicyStepsTable                = "identity.approval_policy_steps"
	ApprovalRequestsTable                   = "identity.approval_requests"
	ApprovalRequestStepsTable               = "identity.approval_request_steps"
	ApprovalDecisionsTable                  = "identity.approval_decisions"
	TenantRBACProvisionReceiptsTable        = "identity.tenant_rbac_provision_receipts"
	ApprovalPolicyReceiptsTable             = "identity.approval_policy_receipts"
	RegistrationReceiptsTable               = "identity.registration_receipts"
	ProjectPermissionProvisionReceiptsTable = "identity.project_permission_provision_receipts"
)

const SchemaExistsQuery = "SELECT to_regclass(?) IS NOT NULL"
