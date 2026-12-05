package impl

import (
	"net/http"

	accountprotected "grovehub/services/identity/internal/app/controller/account/protected"
	accountprotectedimpl "grovehub/services/identity/internal/app/controller/account/protected/impl"
	accountroleprotected "grovehub/services/identity/internal/app/controller/accountrole/protected"
	accountroleprotectedimpl "grovehub/services/identity/internal/app/controller/accountrole/protected/impl"
	activationpublic "grovehub/services/identity/internal/app/controller/activation/public"
	activationpublicimpl "grovehub/services/identity/internal/app/controller/activation/public/impl"
	approvalprotected "grovehub/services/identity/internal/app/controller/approval/protected"
	approvalprotectedimpl "grovehub/services/identity/internal/app/controller/approval/protected/impl"
	authprotected "grovehub/services/identity/internal/app/controller/authentication/protected"
	authprotectedimpl "grovehub/services/identity/internal/app/controller/authentication/protected/impl"
	authpublic "grovehub/services/identity/internal/app/controller/authentication/public"
	authpublicimpl "grovehub/services/identity/internal/app/controller/authentication/public/impl"
	capabilityprotected "grovehub/services/identity/internal/app/controller/capability/protected"
	capabilityimpl "grovehub/services/identity/internal/app/controller/capability/protected/impl"
	roleprotected "grovehub/services/identity/internal/app/controller/role/protected"
	roleprotectedimpl "grovehub/services/identity/internal/app/controller/role/protected/impl"
	accountrolemapper "grovehub/services/identity/internal/app/mappers/accountrole/impl"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval/impl"
	"grovehub/services/identity/internal/app/routes"
	profileimpl "grovehub/services/identity/internal/app/services/account/operations/personprofile/impl"
	cookieimpl "grovehub/services/identity/internal/app/transport/cookies/impl"
)

type controllerGraph struct {
	capabilityController  capabilityprotected.CapabilityController
	publicAuth            authpublic.AuthenticationController
	protectedAuth         authprotected.AuthenticationController
	publicActivation      activationpublic.ActivationController
	protectedAccount      accountprotected.AccountController
	roleController        roleprotected.RoleController
	accountroleController accountroleprotected.AccountRoleController
	approvalController    approvalprotected.ApprovalController
}

func (b *builder) newControllers(services serviceGraph) controllerGraph {
	manager := cookieimpl.New()
	return controllerGraph{
		capabilityController:  capabilityimpl.New(services.capabilities),
		publicAuth:            authpublicimpl.New(services.auth, manager),
		protectedAuth:         authprotectedimpl.New(services.auth, manager),
		publicActivation:      activationpublicimpl.New(services.account, manager),
		protectedAccount:      accountprotectedimpl.New(services.account, services.catalog, profileimpl.New(services.account, b.foundation, services.policy)),
		roleController:        roleprotectedimpl.New(services.roles),
		accountroleController: accountroleprotectedimpl.New(services.accountRoles, accountrolemapper.New()),
		approvalController:    approvalprotectedimpl.New(services.approvalReads, services.approvalMutations, services.approvalExecutor, approvalmapper.New()),
	}
}

func (controllers controllerGraph) RegisterHTTP(mux *http.ServeMux) {
	routes.RegisterHTTP(mux, controllers.publicAuth, controllers.protectedAuth, controllers.publicActivation, controllers.protectedAccount, controllers.roleController, controllers.accountroleController, controllers.approvalController, controllers.capabilityController)
}

func (module *runtime) RouteLimits() map[string]int {
	return routes.RouteLimits()
}
