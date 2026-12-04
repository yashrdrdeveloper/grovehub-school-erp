package capability

// Action keys are the stable discovery response contract.
const (
	AuditSearch              = "auditSearch"
	AccountSearch            = "accountSearch"
	AccountView              = "accountView"
	AccountCreate            = "accountCreate"
	AccountUpdate            = "accountUpdate"
	AccountResendInvitation  = "accountResendInvitation"
	RoleSearch               = "roleSearch"
	RoleView                 = "roleView"
	RoleCreate               = "roleCreate"
	RoleUpdate               = "roleUpdate"
	RolePermissionsView      = "rolePermissionsView"
	RolePermissionsSubmit    = "rolePermissionsSubmit"
	AccountRolesView         = "accountRolesView"
	AccountRolesSubmit       = "accountRolesSubmit"
	PermissionCatalog        = "permissionCatalog"
	AccountSuspendRequest    = "accountSuspendRequest"
	AccountActivateRequest   = "accountActivateRequest"
	AccountDeactivateRequest = "accountDeactivateRequest"
	RoleActivateRequest      = "roleActivateRequest"
	RoleDeactivateRequest    = "roleDeactivateRequest"
)
