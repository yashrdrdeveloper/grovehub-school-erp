package routes

import (
	"net/http"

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

// RegisterHTTP only composes annotated, generated route groups.
// Authentication and authorization are enforced by the Launcher gateway.
// @Routes /identity
func RegisterHTTP(mux *http.ServeMux, publicAuth authpublic.AuthenticationController, protectedAuth authprotected.AuthenticationController, publicActivation activationpublic.ActivationController, protectedAccount accountprotected.AccountController, roleController roleprotected.RoleController, accountroleController accountroleprotected.AccountRoleController, approvalController approvalprotected.ApprovalController, capabilityController capabilityprotected.CapabilityController) {
	registerPublicAuthenticationRoutes(mux, publicAuth)
	registerProtectedAuthenticationRoutes(mux, protectedAuth)
	registerPublicActivationRoutes(mux, publicActivation)
	registerProtectedAccountRoutes(mux, protectedAccount)
	registerProtectedRoleRoutes(mux, roleController)
	registerProtectedAccountRoleRoutes(mux, accountroleController)
	registerProtectedApprovalRoutes(mux, approvalController)
	registerProtectedCapabilityRoutes(mux, capabilityController)
}

func RegisterSessionResolution(mux *http.ServeMux, controller sessionrestricted.SessionController) {
	registerRestrictedSessionRoutes(mux, controller)
}

func RegisterProjectCatalog(mux *http.ServeMux, controller projectcatalogrestricted.ProjectCatalogController) {
	registerRestrictedProjectCatalogRoutes(mux, controller)
}
