package routepolicy

// Route keys shared with capability discovery.
const (
	AuditTenantSearch     = "AUDIT tenant search"
	RoleSearch            = "POST /identity/protected/roles/search"
	RoleGet               = "GET /identity/protected/roles/{roleId}"
	RoleCreate            = "POST /identity/protected/roles"
	RoleUpdate            = "PATCH /identity/protected/roles/{roleId}"
	RolePermissions       = "GET /identity/protected/roles/{roleId}/permissions"
	ApprovalPermissions   = "POST /identity/protected/approvals/permissions"
	AccountRoleGet        = "GET /identity/protected/account-roles/{accountId}"
	ApprovalAssignments   = "POST /identity/protected/approvals/assignments"
	CapabilityPermissions = "GET /identity/protected/capabilities/permissions"
)
