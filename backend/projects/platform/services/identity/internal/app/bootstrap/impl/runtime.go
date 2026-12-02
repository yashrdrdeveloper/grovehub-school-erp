package impl

import (
	"context"
	"log/slog"
	"net/http"
	"sync"

	"grovehub/libs/platform/session"
	accountclient "grovehub/services/identity/client/account"
	"grovehub/services/identity/internal/app/bootstrap"
	sessioncontroller "grovehub/services/identity/internal/app/controller/session/restricted/impl"
	"grovehub/services/identity/internal/app/routes"
	security "grovehub/services/identity/internal/app/services/security"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type runtime struct {
	logger         *slog.Logger
	routes         controllerGraph
	projectCatalog projectControllers
	client         accountclient.Client
	verifier       security.AccessVerifier
	policy         routepolicy.Authorizer
	stop           context.CancelFunc
	done           chan struct{}
	once           sync.Once
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) RegisterHTTP(mux *http.ServeMux) {
	module.routes.RegisterHTTP(mux)
	module.projectCatalog.RegisterHTTP(mux)
	routes.RegisterSessionResolution(mux, sessioncontroller.New(module.verifier))
}

func (module *runtime) VerifyAccess(ctx context.Context, secret string) (session.Principal, error) {
	return module.verifier.VerifyAccess(ctx, secret)
}

func (module *runtime) AccountClient() accountclient.Client {
	return module.client
}

func (module *runtime) Close() {
	module.once.Do(func() {
		if module.stop != nil {
			module.stop()
		}
		if module.done != nil {
			<-module.done
		}
	})
}

func (module *runtime) AuthorizeProtectedRoute(ctx context.Context, pattern string) error {
	return module.policy.Authorize(ctx, pattern)
}

func (module *runtime) VerifyDelegatedSession(ctx context.Context, sessionID string) (session.Principal, error) {
	return module.verifier.VerifyDelegatedSession(ctx, sessionID)
}
