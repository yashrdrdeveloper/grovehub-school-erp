package authorization

type PermissionCode string

const (
	AccountCreate           PermissionCode = "IDENTITY_ACCOUNT_CREATE"
	AccountSearch           PermissionCode = "IDENTITY_ACCOUNT_SEARCH"
	AccountView             PermissionCode = "IDENTITY_ACCOUNT_VIEW"
	AccountUpdate           PermissionCode = "IDENTITY_ACCOUNT_UPDATE"
	AccountSuspend          PermissionCode = "IDENTITY_ACCOUNT_SUSPEND"
	AccountActivate         PermissionCode = "IDENTITY_ACCOUNT_ACTIVATE"
	AccountDeactivate       PermissionCode = "IDENTITY_ACCOUNT_DEACTIVATE"
	AccountResendInvitation PermissionCode = "IDENTITY_ACCOUNT_RESEND_INVITATION"
	AccountSelfView         PermissionCode = "IDENTITY_ACCOUNT_SELF_VIEW"
	RoleView                PermissionCode = "IDENTITY_ROLE_VIEW"
	RoleCreate              PermissionCode = "IDENTITY_ROLE_CREATE"
	RoleUpdate              PermissionCode = "IDENTITY_ROLE_UPDATE"
	RoleDeactivate          PermissionCode = "IDENTITY_ROLE_DEACTIVATE"
	RolePermissionView      PermissionCode = "IDENTITY_ROLE_PERMISSION_VIEW"
	RolePermissionManage    PermissionCode = "IDENTITY_ROLE_PERMISSION_MANAGE"
	AccountRoleView         PermissionCode = "IDENTITY_ACCOUNT_ROLE_VIEW"
	AccountRoleAssign       PermissionCode = "IDENTITY_ACCOUNT_ROLE_ASSIGN"
	AuditView               PermissionCode = "IDENTITY_AUDIT_VIEW"
	PermissionView          PermissionCode = "IDENTITY_PERMISSION_VIEW"
	PermissionRegister      PermissionCode = "IDENTITY_PERMISSION_REGISTER"
	FeatureView             PermissionCode = "IDENTITY_FEATURE_VIEW"
	FeatureManage           PermissionCode = "IDENTITY_FEATURE_MANAGE"
	FeatureRegister         PermissionCode = "IDENTITY_FEATURE_REGISTER"
)

type PermissionDefinition struct {
	Module     string
	Delegation DelegationScope
	Code       PermissionCode
	Name       string
	Feature    FeatureCode
}
