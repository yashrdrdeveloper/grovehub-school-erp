package impl

import (
	"context"
	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/gateway/workload/delegation"
	"grovehub/libs/platform/session"
	clientprincipal "grovehub/services/integration/client/principal"
	"net/http"
)

func (module *RouteVerifier) verifyActorWorkload(ctx context.Context, request *http.Request, capability string) (context.Context, error) {
	if request.URL.RawQuery != "" || request.URL.ForceQuery || request.URL.RawPath != "" ||
		len(request.Header.Values("X-GH-Project-ID")) != 0 {
		return nil, coregateway.ErrWorkloadDenied
	}
	if utils.IsNull(module.identity) {
		return nil, coregateway.ErrWorkloadDenied
	}
	actors := module.identity.AccessVerifier()
	if utils.IsNull(actors) {
		return nil, coregateway.ErrWorkloadDenied
	}
	verified, err := delegation.Verify(ctx, request, module.registry, actors, capability, func(_ context.Context, actor session.Principal, _ string) error {
		if actor.TenantID == "" || actor.PersonGID == "" {
			return coregateway.ErrWorkloadDenied
		}
		return nil
	})
	if err != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	actor, ok := session.PrincipalFrom(verified)
	if !ok || actor.TenantID == "" || actor.PersonGID == "" {
		return nil, coregateway.ErrWorkloadDenied
	}
	return clientprincipal.WithVerifiedPrincipal(verified, clientprincipal.VerifiedPrincipal{TenantID: actor.TenantID, ActorGID: actor.PersonGID}), nil
}
