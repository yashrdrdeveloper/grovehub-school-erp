package authorization

// Action keys are the stable discovery response contract.
const (
	ActionAuditSearch              = "auditSearch"
	ActionAccountSearch            = "accountSearch"
	ActionAccountView              = "accountView"
	ActionAccountCreate            = "accountCreate"
	ActionAccountUpdate            = "accountUpdate"
	ActionAccountResendInvitation  = "accountResendInvitation"
	ActionRoleSearch               = "roleSearch"
	ActionRoleView                 = "roleView"
	ActionRoleCreate               = "roleCreate"
	ActionRoleUpdate               = "roleUpdate"
	ActionRolePermissionsView      = "rolePermissionsView"
	ActionRolePermissionsSubmit    = "rolePermissionsSubmit"
	ActionAccountRolesView         = "accountRolesView"
	ActionAccountRolesSubmit       = "accountRolesSubmit"
	ActionPermissionCatalog        = "permissionCatalog"
	ActionAccountSuspendRequest    = "accountSuspendRequest"
	ActionAccountActivateRequest   = "accountActivateRequest"
	ActionAccountDeactivateRequest = "accountDeactivateRequest"
	ActionRoleActivateRequest      = "roleActivateRequest"
	ActionRoleDeactivateRequest    = "roleDeactivateRequest"
)
