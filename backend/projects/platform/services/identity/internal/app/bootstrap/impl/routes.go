package impl

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	accountprotected "grovehub/services/identity/internal/app/controller/account/restricted"
	accountprotectedimpl "grovehub/services/identity/internal/app/controller/account/restricted/impl"
	accountroleprotected "grovehub/services/identity/internal/app/controller/accountrole/restricted"
	accountroleprotectedimpl "grovehub/services/identity/internal/app/controller/accountrole/restricted/impl"
	activationpublic "grovehub/services/identity/internal/app/controller/activation/restricted"
	activationpublicimpl "grovehub/services/identity/internal/app/controller/activation/restricted/impl"
	approvalprotected "grovehub/services/identity/internal/app/controller/approval/restricted"
	approvalprotectedimpl "grovehub/services/identity/internal/app/controller/approval/restricted/impl"
	authenticationrestricted "grovehub/services/identity/internal/app/controller/authentication/restricted"
	authenticationimpl "grovehub/services/identity/internal/app/controller/authentication/restricted/impl"
	capabilityprotected "grovehub/services/identity/internal/app/controller/capability/restricted"
	capabilityimpl "grovehub/services/identity/internal/app/controller/capability/restricted/impl"
	roleprotected "grovehub/services/identity/internal/app/controller/role/restricted"
	roleprotectedimpl "grovehub/services/identity/internal/app/controller/role/restricted/impl"
	sessioncontroller "grovehub/services/identity/internal/app/controller/session/restricted/impl"
	accountrolemapper "grovehub/services/identity/internal/app/mappers/accountrole/impl"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval/impl"
	identityroutes "grovehub/services/identity/internal/app/routes"
	profileimpl "grovehub/services/identity/internal/app/services/account/operations/personprofile/impl"
	cookieimpl "grovehub/services/identity/internal/app/transport/cookies/impl"
)

type controllerGraph struct {
	capabilityController  capabilityprotected.CapabilityController
	authentication        authenticationrestricted.AuthenticationController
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
		authentication:        authenticationimpl.New(services.auth, manager),
		publicActivation:      activationpublicimpl.New(services.account, manager),
		protectedAccount:      accountprotectedimpl.New(services.account, services.catalog, profileimpl.New(services.account, b.foundation, services.policy)),
		roleController:        roleprotectedimpl.New(services.roles),
		accountroleController: accountroleprotectedimpl.New(services.accountRoles, accountrolemapper.New()),
		approvalController:    approvalprotectedimpl.New(services.approvalReads, services.approvalMutations, services.approvalExecutor, approvalmapper.New()),
	}
}

func (module *runtime) Routes() platformbootstrap.Routes {
	return identityroutes.WithAliases(identityroutes.PlatformRoutes(
		module.routes.authentication, module.routes.publicActivation,
		module.routes.protectedAccount, module.routes.roleController, module.routes.accountroleController,
		module.routes.approvalController, module.routes.capabilityController, module.projectCatalog,
		sessioncontroller.New(module.verifier),
	), module.routeVerifier.VerifyRouteWorkload, module.routeVerifier.AdaptIdentityProof)
}
