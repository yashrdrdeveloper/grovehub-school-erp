package impl

import (
	"context"
	"net/http"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/gateway/workload/delegation"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/audit/internal/app/accessor/identity"
	"grovehub/services/audit/internal/app/services/security"
)

type routeVerifier struct {
	authorization authorization.Verifier
	identity      identity.Accessor
}

var _ security.RouteVerifier = (*routeVerifier)(nil)

func NewRouteVerifier(verifier authorization.Verifier, accessor identity.Accessor) security.RouteVerifier {
	return &routeVerifier{authorization: verifier, identity: accessor}
}

func (v *routeVerifier) VerifyRouteWorkload(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil || utils.IsNull(v.authorization) ||
		policy.Capability != "audit.search" || policy.TargetScope != string(scope.Tenant) ||
		request.Method != http.MethodPost || request.Pattern != "POST /audit/restricted/search" ||
		request.URL.Path != "/audit/restricted/search" || request.URL.RawPath != "" ||
		request.URL.RawQuery != "" || request.URL.ForceQuery ||
		len(request.Header.Values("X-GH-Project-ID")) != 0 {
		return nil, coregateway.ErrWorkloadDenied
	}
	if utils.IsNull(v.identity) {
		return nil, coregateway.ErrWorkloadDenied
	}
	actors := v.identity.AccessVerifier()
	if utils.IsNull(actors) {
		return nil, coregateway.ErrWorkloadDenied
	}
	return delegation.Verify(ctx, request, v.authorization, actors, policy.Capability, func(verified context.Context, actor session.Principal, _ string) error {
		if session.CheckTenantSession(verified, actor.TenantID, actor.SessionGeneration) != nil {
			return coregateway.ErrWorkloadDenied
		}
		return nil
	})
}
