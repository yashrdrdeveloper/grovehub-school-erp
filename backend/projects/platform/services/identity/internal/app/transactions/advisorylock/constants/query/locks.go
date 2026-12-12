package query

const (
	GlobalShared               = `SELECT pg_advisory_xact_lock_shared(hashtextextended('identity:authority:global:v1', 0))`
	GlobalExclusive            = `SELECT pg_advisory_xact_lock(hashtextextended('identity:authority:global:v1', 0))`
	Tenant                     = `SELECT pg_advisory_xact_lock(hashtextextended('identity:authority:' || CAST(? AS text), 0))`
	RBACProvision              = `SELECT pg_advisory_xact_lock(hashtextextended('identity:rbac:provision:v1', 0))`
	ApprovalPolicyProvisioning = `LOCK TABLE identity.accounts, identity.roles, identity.role_personas,
identity.role_permissions, identity.account_roles, identity.features, identity.permissions,
identity.tenant_features, identity.approval_policies, identity.approval_policy_steps
IN SHARE ROW EXCLUSIVE MODE`
	BootstrapAdministrator = `SELECT pg_advisory_xact_lock(743029, 119033)`
)
