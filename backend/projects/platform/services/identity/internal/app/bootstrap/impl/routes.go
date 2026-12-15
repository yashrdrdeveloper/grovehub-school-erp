package impl

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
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
	sessioncontroller "grovehub/services/identity/internal/app/controller/session/restricted/impl"
	accountrolemapper "grovehub/services/identity/internal/app/mappers/accountrole/impl"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval/impl"
	identityroutes "grovehub/services/identity/internal/app/routes"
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

func (b *composition) newControllers(services serviceGraph) controllerGraph {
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

func (module *runtime) Routes() platformbootstrap.Routes {
	return identityroutes.WithAliases(identityroutes.PlatformRoutes(
		module.routes.publicAuth, module.routes.protectedAuth, module.routes.publicActivation,
		module.routes.protectedAccount, module.routes.roleController, module.routes.accountroleController,
		module.routes.approvalController, module.routes.capabilityController, module.projectCatalog,
		sessioncontroller.New(module.verifier),
	), module.routeVerifier.VerifyRouteWorkload, module.routeVerifier.AdaptIdentityProof)
}
