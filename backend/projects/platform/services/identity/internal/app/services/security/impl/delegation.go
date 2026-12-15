package impl

import (
	"context"
	"net/http"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/gateway/workload/delegation"
	"grovehub/libs/platform/session"
)

func (module *RouteVerifier) verifyDelegatedActor(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if policy.AuthorizationRoute == "" || policy.Capability == "" || utils.IsNull(module.policy) || utils.IsNull(module.verifier) {
		return nil, coregateway.ErrWorkloadDenied
	}
	return delegation.Verify(ctx, request, module.registry, module.verifier, policy.Capability,
		func(verified context.Context, _ session.Principal, _ string) error {
			return module.policy.Authorize(verified, policy.AuthorizationRoute)
		})
}
