package routes

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	accountprotected "grovehub/services/identity/internal/app/controller/account/protected"
	accountroleprotected "grovehub/services/identity/internal/app/controller/accountrole/protected"
	activationpublic "grovehub/services/identity/internal/app/controller/activation/public"
	approvalprotected "grovehub/services/identity/internal/app/controller/approval/protected"
	authprotected "grovehub/services/identity/internal/app/controller/authentication/protected"
	authpublic "grovehub/services/identity/internal/app/controller/authentication/public"
	capabilityprotected "grovehub/services/identity/internal/app/controller/capability/protected"
	projectcatalogrestricted "grovehub/services/identity/internal/app/controller/projectcatalog/restricted"
	roleprotected "grovehub/services/identity/internal/app/controller/role/protected"
	sessionrestricted "grovehub/services/identity/internal/app/controller/session/restricted"
)

// PlatformRoutes returns the generated route set for Identity's public and
// authenticated HTTP controllers. Launcher consumes this metadata through the
// shared Gateway and does not register service handlers itself.
// @Routes /identity
func PlatformRoutes(publicAuth authpublic.AuthenticationController, protectedAuth authprotected.AuthenticationController, publicActivation activationpublic.ActivationController, protectedAccount accountprotected.AccountController, roleController roleprotected.RoleController, accountroleController accountroleprotected.AccountRoleController, approvalController approvalprotected.ApprovalController, capabilityController capabilityprotected.CapabilityController, projectCatalog projectcatalogrestricted.ProjectCatalogController, session sessionrestricted.SessionController) platformbootstrap.Routes {
	var result platformbootstrap.Routes
	result = append(result, describePublicAuthenticationRoutes(publicAuth)...)
	result = append(result, describeProtectedAuthenticationRoutes(protectedAuth)...)
	result = append(result, describePublicActivationRoutes(publicActivation)...)
	result = append(result, describeProtectedAccountRoutes(protectedAccount)...)
	result = append(result, describeProtectedRoleRoutes(roleController)...)
	result = append(result, describeProtectedAccountRoleRoutes(accountroleController)...)
	result = append(result, describeProtectedApprovalRoutes(approvalController)...)
	result = append(result, describeProtectedCapabilityRoutes(capabilityController)...)
	result = append(result, describeRestrictedProjectCatalogRoutes(projectCatalog)...)
	result = append(result, describeRestrictedSessionRoutes(session)...)
	return result
}
