package routes

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	accountprotected "grovehub/services/identity/internal/app/controller/account/restricted"
	accountroleprotected "grovehub/services/identity/internal/app/controller/accountrole/restricted"
	activationpublic "grovehub/services/identity/internal/app/controller/activation/restricted"
	approvalprotected "grovehub/services/identity/internal/app/controller/approval/restricted"
	authenticationrestricted "grovehub/services/identity/internal/app/controller/authentication/restricted"
	capabilityprotected "grovehub/services/identity/internal/app/controller/capability/restricted"
	projectcatalogrestricted "grovehub/services/identity/internal/app/controller/projectcatalog/restricted"
	roleprotected "grovehub/services/identity/internal/app/controller/role/restricted"
	sessionrestricted "grovehub/services/identity/internal/app/controller/session/restricted"
)

// PlatformRoutes returns the generated route set for Identity's restricted HTTP controllers. Launcher consumes this metadata through the
// shared Gateway and does not register service handlers itself.
// @Routes /identity
func PlatformRoutes(authentication authenticationrestricted.AuthenticationController, publicActivation activationpublic.ActivationController, protectedAccount accountprotected.AccountController, roleController roleprotected.RoleController, accountroleController accountroleprotected.AccountRoleController, approvalController approvalprotected.ApprovalController, capabilityController capabilityprotected.CapabilityController, projectCatalog projectcatalogrestricted.ProjectCatalogController, session sessionrestricted.SessionController) platformbootstrap.Routes {
	var result platformbootstrap.Routes
	result = append(result, describeRestrictedAuthenticationRoutes(authentication)...)
	result = append(result)
	result = append(result, describeRestrictedActivationRoutes(publicActivation)...)
	result = append(result, describeRestrictedAccountRoutes(protectedAccount)...)
	result = append(result, describeRestrictedRoleRoutes(roleController)...)
	result = append(result, describeRestrictedAccountRoleRoutes(accountroleController)...)
	result = append(result, describeRestrictedApprovalRoutes(approvalController)...)
	result = append(result, describeRestrictedCapabilityRoutes(capabilityController)...)
	result = append(result, describeRestrictedProjectCatalogRoutes(projectCatalog)...)
	result = append(result, describeRestrictedSessionRoutes(session)...)
	return result
}
