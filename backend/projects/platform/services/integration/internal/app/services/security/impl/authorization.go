package impl

import (
	"context"
	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	"net/http"
)

func (module *RouteVerifier) authorizeWorkload(ctx context.Context, request *http.Request, target scope.Target, capability string, requirePlatformCaller bool) (context.Context, error) {
	verified, err := authorization.AuthorizeHTTP(ctx, request, module.registry, authorization.HTTPPolicy{Target: target, Capability: capability})
	if err != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	execution, err := scope.Require(verified, target, capability)
	if err != nil || execution.PrincipalType != scope.Workload ||
		(requirePlatformCaller && execution.CallerProjectID != "") {
		return nil, coregateway.ErrWorkloadDenied
	}
	return verified, nil
}
