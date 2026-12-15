package impl

import (
	"context"
	"net/http"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	security "grovehub/services/identity/internal/app/services/security"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type RouteVerifier struct {
	registry authorization.Verifier
	verifier security.AccessVerifier
	policy   routepolicy.Authorizer
}

func NewRouteVerifier(registry authorization.Verifier, verifier security.AccessVerifier, policy routepolicy.Authorizer) *RouteVerifier {
	return &RouteVerifier{registry, verifier, policy}
}

func (module *RouteVerifier) VerifyRouteWorkload(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil || utils.IsNull(module.registry) {
		return nil, coregateway.ErrWorkloadDenied
	}
	if policy.RequireActor {
		return module.verifyDelegatedActor(ctx, request, policy)
	}
	return module.verifyRegistryWorkload(ctx, request, policy)
}
