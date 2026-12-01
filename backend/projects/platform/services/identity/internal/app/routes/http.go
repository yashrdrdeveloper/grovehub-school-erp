package routes

import (
	"net/http"

	accountprotected "grovehub/services/identity/internal/app/controller/account/protected"
	accountrestricted "grovehub/services/identity/internal/app/controller/account/restricted"
	accountroleprotected "grovehub/services/identity/internal/app/controller/accountrole/protected"
	activationpublic "grovehub/services/identity/internal/app/controller/activation/public"
	approvalprotected "grovehub/services/identity/internal/app/controller/approval/protected"
	authprotected "grovehub/services/identity/internal/app/controller/authentication/protected"
	authpublic "grovehub/services/identity/internal/app/controller/authentication/public"
	capabilityprotected "grovehub/services/identity/internal/app/controller/capability/protected"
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

// RegisterAccountClient is intentionally separate from the externally mounted
// route graph. Its controller delegates to the same guarded account service.
func RegisterAccountClient(mux *http.ServeMux, controller accountrestricted.AccountController) {
	registerRestrictedAccountRoutes(mux, controller)
}
