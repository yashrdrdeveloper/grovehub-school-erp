package impl

import (
	"context"
	"log/slog"
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	accountclient "grovehub/services/identity/client/account"
	permissionclient "grovehub/services/identity/client/permissions"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/workers"
	projectcatalog "grovehub/services/identity/internal/app/controller/projectcatalog/restricted"
	sessioncontroller "grovehub/services/identity/internal/app/controller/session/restricted/impl"
	"grovehub/services/identity/internal/app/routes"
	security "grovehub/services/identity/internal/app/services/security"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type runtime struct {
	logger         *slog.Logger
	routes         controllerGraph
	projectCatalog projectcatalog.ProjectCatalogController
	client         accountclient.Client
	permissions    permissionclient.Client
	verifier       security.AccessVerifier
	policy         routepolicy.Authorizer
	worker         workers.Handle
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) RegisterHTTP(mux *http.ServeMux) {
	module.routes.RegisterHTTP(mux)
	routes.RegisterProjectCatalog(mux, module.projectCatalog)
	routes.RegisterSessionResolution(mux, sessioncontroller.New(module.verifier))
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

func (module *runtime) Close() {
	if utils.IsNotNull(module) && utils.IsNotNull(module.worker) {
		module.worker.Close()
	}
}

func (module *runtime) AuthorizeProtectedRoute(ctx context.Context, pattern string) error {
	return module.policy.Authorize(ctx, pattern)
}

func (module *runtime) VerifyDelegatedSession(ctx context.Context, sessionID string) (session.Principal, error) {
	return module.verifier.VerifyDelegatedSession(ctx, sessionID)
}
