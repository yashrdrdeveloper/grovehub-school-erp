package authorization

import authconstants "grovehub/services/identity/internal/app/constants/authorization"

func PermissionCatalog() []authconstants.PermissionDefinition {
	return []authconstants.PermissionDefinition{
		{Code: authconstants.AccountCreate, Name: authconstants.AccountCreateName, Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountSearch, Name: authconstants.AccountSearchName, Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountView, Name: authconstants.AccountViewName, Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountUpdate, Name: authconstants.AccountUpdateName, Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountSuspend, Name: authconstants.AccountSuspendName, Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountActivate, Name: authconstants.AccountActivateName, Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountDeactivate, Name: authconstants.AccountDeactivateName, Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountResendInvitation, Name: authconstants.AccountResendInvitationName, Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountSelfView, Name: authconstants.AccountSelfViewName, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RoleView, Name: authconstants.RoleViewName, Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RoleCreate, Name: authconstants.RoleCreateName, Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RoleUpdate, Name: authconstants.RoleUpdateName, Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RoleDeactivate, Name: authconstants.RoleDeactivateName, Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RolePermissionView, Name: authconstants.RolePermissionViewName, Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RolePermissionManage, Name: authconstants.RolePermissionManageName, Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountRoleView, Name: authconstants.AccountRoleViewName, Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountRoleAssign, Name: authconstants.AccountRoleAssignName, Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.PermissionView, Name: authconstants.PermissionViewName, Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.PermissionRegister, Name: authconstants.PermissionRegisterName, Module: authconstants.IdentityModule, Delegation: authconstants.PlatformOnly},
		{Code: authconstants.FeatureView, Name: authconstants.FeatureViewName, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.FeatureManage, Name: authconstants.FeatureManageName, Module: authconstants.IdentityModule, Delegation: authconstants.PlatformOnly},
		{Code: authconstants.FeatureRegister, Name: authconstants.FeatureRegisterName, Module: authconstants.IdentityModule, Delegation: authconstants.PlatformOnly},
	}
}

func FindPermission(code authconstants.PermissionCode) (authconstants.PermissionDefinition, bool) {
	for _, item := range PermissionCatalog() {
		if item.Code == code {
			return item, true
		}
	}
	return authconstants.PermissionDefinition{}, false
}
