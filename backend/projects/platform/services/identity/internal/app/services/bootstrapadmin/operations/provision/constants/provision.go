package constants

import "time"

const (
	RunnerRequiredMessage           = "Identity administrator command runner required"
	CommandName                     = "identity-bootstrap-admin"
	DiagnosticPrefix                = "bootstrap-admin:"
	OperationTimeout                = 30 * time.Second
	MaximumInitialAccounts          = 3
	InitialAccountVersion           = 1
	InitialCredentialVersion        = 1
	MaximumEmailBytes               = 254
	MaximumPersonNameBytes          = 100
	MinimumPasswordBytes            = 12
	MaximumPasswordBytes            = 256
	PasswordInputBufferBytes        = 512
	EmailFlagName                   = "email"
	FirstNameFlagName               = "first-name"
	LastNameFlagName                = "last-name"
	TenantFlagName                  = "tenant-id"
	PersonGIDFlagName               = "person-gid"
	PasswordStdinFlagName           = "password-stdin"
	ConfirmBootstrapFlagName        = "confirm-bootstrap"
	CheckOnlyFlagName               = "check-only"
	AttachExistingFlagName          = "attach-existing"
	CheckOnlyFlagDescription        = "check whether a tenant is eligible without creating an account"
	TenantEligibleOutput            = "eligible"
	TenantIneligibleOutput          = "ineligible"
	AccessAlreadyPresentOutput      = "already-access"
	ExistingAccountCanJoinOutput    = "attach-existing"
	NewIdentityAccountOutput        = "new-account"
	MembershipAddedNotice           = "Existing Identity account now has access. Account ID: %s | Tenant ID: %s\nExisting password and credentials were preserved.\n"
	PersonAlreadyHasAccountMessage  = "this Foundation Person already has an Identity account in another tenant; use a different person and email"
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
