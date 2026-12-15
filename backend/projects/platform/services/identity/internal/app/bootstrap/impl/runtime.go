package impl

import (
	"context"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	accountclient "grovehub/services/identity/client/account"
	permissionclient "grovehub/services/identity/client/permissions"
	"grovehub/services/identity/internal/app/bootstrap"

	projectcatalog "grovehub/services/identity/internal/app/controller/projectcatalog/restricted"

	security "grovehub/services/identity/internal/app/services/security"
	securityimpl "grovehub/services/identity/internal/app/services/security/impl"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type runtime struct {
	routes         controllerGraph
	projectCatalog projectcatalog.ProjectCatalogController
	client         accountclient.Client
	permissions    permissionclient.Client
	registrar      permissionclient.Registrar
	verifier       security.AccessVerifier
	routeVerifier  *securityimpl.RouteVerifier
	policy         routepolicy.Authorizer
	lifecycle      platformbootstrap.Workers
	workers        []func(context.Context)
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) VerifyAccess(ctx context.Context, secret string) (session.Principal, error) {
	return module.verifier.VerifyAccess(ctx, secret)
}

func (module *runtime) AccountClient() accountclient.Client {
	return module.client
}

func (module *runtime) PermissionsClient() permissionclient.Client {
	return module.permissions
}

func (module *runtime) PermissionsRegistrar() permissionclient.Registrar {
	return module.registrar
}

func (module *runtime) Start(startup, workers context.Context) error {
	if err := startup.Err(); err != nil {
		return err
	}
	return module.lifecycle.Start(workers, module.workers...)
}
func (module *runtime) Ready(ctx context.Context) error {
	return module.lifecycle.Ready(ctx, len(module.workers) > 0)
}
func (module *runtime) Close(ctx context.Context) error {
	return module.lifecycle.Close(ctx, nil)
}

func (module *runtime) AuthorizeProtectedRoute(ctx context.Context, pattern string) error {
	return module.policy.Authorize(ctx, pattern)
}

func (module *runtime) VerifyDelegatedSession(ctx context.Context, sessionID string) (session.Principal, error) {
	return module.verifier.VerifyDelegatedSession(ctx, sessionID)
}
