// Package workload composes the live Registry authorization strategies.
package workload

import (
	"context"
	"net/http"

	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/authorization"
	auditstrategy "grovehub/libs/platform/gateway/workload/strategies/audit"
	"grovehub/libs/platform/gateway/workload/strategies/foundation"
	identitystrategy "grovehub/libs/platform/gateway/workload/strategies/identity"
	integrationstrategy "grovehub/libs/platform/gateway/workload/strategies/integration"
	"grovehub/libs/platform/session"
)

// ActorVerifier independently authenticates user sessions and authorizes
// protected operations. It does not accept workload-asserted user identities.
type ActorVerifier interface {
	session.AccessVerifier
	session.ProtectedRouteAuthorizer
}

// RouteVerifier binds one additional restricted endpoint to its verifier.
// The route pattern comes from the generated/shared route contract.
type RouteVerifier struct {
	Pattern  string
	Verifier core.WorkloadVerifier
}

// NewRegistry composes the same boundary for the launcher and test runtimes.
// Every business route uses live grants; the final verifier handles only
// the provider-authenticated Gmail webhook.
func NewRegistry(registry authorization.Verifier, actors ActorVerifier, webhook core.WorkloadVerifier, routeVerifiers ...RouteVerifier) core.WorkloadVerifier {
	if registry == nil || actors == nil {
		return &denyAll{}
	}
	var verifier core.WorkloadVerifier = &denyAll{}
	if webhook != nil {
		verifier = integrationstrategy.NewWebhook(webhook)
	}
	for index := len(routeVerifiers) - 1; index >= 0; index-- {
		registered := routeVerifiers[index]
		verifier = &registeredRoute{route: registered, next: verifier}
	}
	verifier = auditstrategy.WithRegistry(registry, actors, verifier)
	verifier = integrationstrategy.WithRegistry(registry, actors, verifier)
	verifier = identitystrategy.WithRegistry(registry, actors, verifier)
	return foundation.WithRegistry(registry, verifier)
}

type registeredRoute struct {
	route RouteVerifier
	next  core.WorkloadVerifier
}

func (v *registeredRoute) VerifyWorkload(ctx context.Context, request *http.Request) (context.Context, error) {
	if request != nil && request.Pattern == v.route.Pattern {
		if v.route.Verifier == nil {
			return nil, core.ErrWorkloadDenied
		}
		return v.route.Verifier.VerifyWorkload(ctx, request)
	}
	if v.next == nil {
		return nil, core.ErrWorkloadDenied
	}
	return v.next.VerifyWorkload(ctx, request)
}

type denyAll struct{}

func (*denyAll) VerifyWorkload(context.Context, *http.Request) (context.Context, error) {
	return nil, core.ErrWorkloadDenied
}
