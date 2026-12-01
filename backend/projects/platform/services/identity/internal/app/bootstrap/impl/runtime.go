package impl

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"

	"grovehub/libs/platform/session"
	accountclient "grovehub/services/identity/client/account"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	sessioncontroller "grovehub/services/identity/internal/app/controller/session/restricted/impl"
	"grovehub/services/identity/internal/app/routes"
	security "grovehub/services/identity/internal/app/services/security"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type runtime struct {
	logger   *slog.Logger
	routes   controllerGraph
	projectCatalog http.Handler
	projectActivation http.Handler
	projectEntitlement http.Handler
	projectProvision http.Handler
	client   accountclient.Client
	verifier security.AccessVerifier
	policy *routepolicy.Policy
	stop     context.CancelFunc
	done     chan struct{}
	once     sync.Once
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) RegisterHTTP(mux *http.ServeMux) {
	module.routes.RegisterHTTP(mux)
	mux.Handle("POST "+projectcatalog.Path, module.projectCatalog)
	mux.Handle("POST "+projectcatalog.ActivationPath, module.projectActivation)
	mux.Handle("POST "+projectcatalog.EntitlementPath, module.projectEntitlement)
	mux.Handle("POST "+projectcatalog.ProvisionPath, module.projectProvision)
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
	verifier, ok := module.verifier.(interface {
		VerifyDelegatedSession(context.Context, string) (session.Principal, error)
	})
	if !ok {
		return session.Principal{}, errors.New(constants.DelegatedSessionUnavailable)
	}

	return verifier.VerifyDelegatedSession(ctx, sessionID)
}
