package authorization

import authconstants "grovehub/services/identity/internal/app/constants/authorization"

func PermissionCatalog() []authconstants.PermissionDefinition {
	return []authconstants.PermissionDefinition{
		{Code: authconstants.AccountCreate, Name: "Create accounts", Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountSearch, Name: "Search accounts", Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountView, Name: "View accounts", Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountUpdate, Name: "Update accounts", Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountSuspend, Name: "Suspend accounts", Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountActivate, Name: "Activate accounts", Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountDeactivate, Name: "Deactivate accounts", Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountResendInvitation, Name: "Resend invitations", Feature: authconstants.AccountManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountSelfView, Name: "View own account", Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RoleView, Name: "View roles", Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RoleCreate, Name: "Create roles", Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RoleUpdate, Name: "Update roles", Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RoleDeactivate, Name: "Deactivate roles", Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RolePermissionView, Name: "View role permissions", Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.RolePermissionManage, Name: "Manage role permissions", Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountRoleView, Name: "View account roles", Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AccountRoleAssign, Name: "Assign account roles", Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.AuditView, Name: "View tenant RBAC audit history", Feature: authconstants.AuditManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.PermissionView, Name: "View permissions", Feature: authconstants.RoleManagement, Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.PermissionRegister, Name: "Register permissions", Module: authconstants.IdentityModule, Delegation: authconstants.PlatformOnly},
		{Code: authconstants.FeatureView, Name: "View features", Module: authconstants.IdentityModule, Delegation: authconstants.TenantDelegable},
		{Code: authconstants.FeatureManage, Name: "Manage features", Module: authconstants.IdentityModule, Delegation: authconstants.PlatformOnly},
		{Code: authconstants.FeatureRegister, Name: "Register features", Module: authconstants.IdentityModule, Delegation: authconstants.PlatformOnly},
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
