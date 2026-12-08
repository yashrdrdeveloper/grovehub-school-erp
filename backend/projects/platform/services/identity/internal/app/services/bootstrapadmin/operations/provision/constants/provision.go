package constants

import "time"

const (
	CommandName                     = "identity-bootstrap-admin"
	DiagnosticPrefix                = "bootstrap-admin:"
	OperationTimeout                = 30 * time.Second
	MaximumInitialAccounts          = 3
	BootstrapAdvisoryLock           = "SELECT pg_advisory_xact_lock(?, ?)"
	BootstrapLockNamespace          = 743029
	BootstrapLockID                 = 119033
	InitialAccountVersion           = 1
	InitialCredentialVersion        = 1
	MaximumEmailBytes               = 254
	MaximumPersonNameBytes          = 100
	MinimumPasswordBytes            = 12
	MaximumPasswordBytes            = 256
	PasswordInputBufferBytes        = 512
	AccountCountByTenant            = "SELECT COUNT(*) FROM identity.accounts WHERE tenant_id = ?"
	RbacReceiptExistsByTenant       = "SELECT EXISTS (SELECT 1 FROM identity.tenant_rbac_provision_receipts WHERE tenant_id = ?)"
	RoleAssignmentCountByTenant     = "SELECT COUNT(*) FROM identity.account_roles WHERE tenant_id = ?"
	CreateInitialAccount            = "INSERT INTO identity.accounts (account_id, person_gid, tenant_id, email, status, version, search_details, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)"
	CreateInitialPasswordCredential = "INSERT INTO identity.password_credentials (account_id, password_hash, password_changed_at, version, created_at, updated_at) VALUES (?, ?,  ?, ?, ?, ?)"
	EmailFlagName                   = "email"
	FirstNameFlagName               = "first-name"
	LastNameFlagName                = "last-name"
	TenantFlagName                  = "tenant-id"
	PersonGIDFlagName               = "person-gid"
	PasswordStdinFlagName           = "password-stdin"
	ConfirmBootstrapFlagName        = "confirm-bootstrap"
	InitialAccountCreatedNotice     = "Initial account created successfully.\nAccount ID: %s\nTenant ID: %s\n"
	NoRBACGrantsNotice              = "No RBAC grants have been assigned. Use identity-rbac-provision bootstrap with a reviewed manifest."
	NoPasswordOrSessionSecretNotice = "No password or session secret was printed."
)

const (
	EmailFlagDescription            = "Initial administrator email"
	FirstNameFlagDescription        = "First name for a new Foundation Person"
	LastNameFlagDescription         = "Last name for a new Foundation Person"
	TenantFlagDescription           = "Non-empty tenant scope"
	PersonGIDFlagDescription        = "Optional existing ACTIVE Foundation Person UUID"
	PasswordStdinFlagDescription    = "Read the password from stdin (never from flags)"
	ConfirmBootstrapFlagDescription = "Explicitly authorize one-time provisioning"
)
