package impl

import (
	"context"
	"log/slog"
	"sync"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	accountclient "grovehub/services/identity/client/account"
	permissionclient "grovehub/services/identity/client/permissions"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/workers"
	projectcatalog "grovehub/services/identity/internal/app/controller/projectcatalog/restricted"
	sessioncontroller "grovehub/services/identity/internal/app/controller/session/restricted/impl"
	identityroutes "grovehub/services/identity/internal/app/routes"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation"
	security "grovehub/services/identity/internal/app/services/security"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type runtime struct {
	logger           *slog.Logger
	routes           controllerGraph
	projectCatalog   projectcatalog.ProjectCatalogController
	client           accountclient.Client
	permissions      permissionclient.Client
	verifier         security.AccessVerifier
	policy           routepolicy.Authorizer
	worker           workers.Handle
	invitationWorker invitation.WorkerRunner
	db               *gorm.DB
	tenantState      session.TenantStateLookup
	startOnce        sync.Once
	reconcileStop    func()
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) Routes() platformbootstrap.Routes {
	return identityroutes.PlatformRoutes(
		module.routes.publicAuth,
		module.routes.protectedAuth,
		module.routes.publicActivation,
		module.routes.protectedAccount,
		module.routes.roleController,
		module.routes.accountroleController,
		module.routes.approvalController,
		module.routes.capabilityController,
		module.projectCatalog,
		sessioncontroller.New(module.verifier),
	)
}

func (module *runtime) VerifyAccess(ctx context.Context, secret string) (session.Principal, error) {
	return module.verifier.VerifyAccess(ctx, secret)
}

func (module *runtime) AccountClient() accountclient.Client {
	return module.client
}

func (module *runtime) PermissionsClient() permissionclient.Client {
	return module.permissions
}

func (module *runtime) Start(ctx context.Context) error {
	module.startOnce.Do(func() {
		module.startWorkers(ctx, module.invitationWorker)
		module.reconcileStop = StartTenantSessionReconciler(ctx, module.logger, module.db, module.tenantState)
	})
	return nil
}
func (module *runtime) Ready(context.Context) error { return nil }

func (module *runtime) Close(context.Context) error {
	if module.reconcileStop != nil {
		module.reconcileStop()
	}
	if utils.IsNotNull(module) && utils.IsNotNull(module.worker) {
		module.worker.Close()
	}
	return nil
}

func (module *runtime) AuthorizeProtectedRoute(ctx context.Context, pattern string) error {
	return module.policy.Authorize(ctx, pattern)
}

func (module *runtime) VerifyDelegatedSession(ctx context.Context, sessionID string) (session.Principal, error) {
	return module.verifier.VerifyDelegatedSession(ctx, sessionID)
}
