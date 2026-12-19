package routes

import (
	"context"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"net/http"
	"strings"
)

func WithAliases(registered platformbootstrap.Routes, verifier func(context.Context, *http.Request, platformbootstrap.RoutePolicy) (context.Context, error), proof func(http.ResponseWriter, *http.Request, platformbootstrap.RoutePolicy, context.Context) bool) platformbootstrap.Routes {
	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = verifier
		}
		if registered[index].Access == platformbootstrap.Restricted && registered[index].Policy.RequireActor && registered[index].Policy.AuthorizationRoute == "" {
			canonical := strings.Replace(registered[index].Pattern, "/restricted/", "/protected/", 1)
			registered[index].Policy.AuthorizationRoute = registered[index].Method + " " + canonical
		}
		if registered[index].Policy.RequireIdentityProof {
			registered[index].IdentityProofAdapter = proof
		}
	}
	// The public contract document and generated project SDKs still address
	// Identity endpoints under /identity/restricted. Keep those service-owned
	// paths as aliases while the canonical descriptors distinguish public and
	// protected ingress tiers. Every alias carries the exact same owner policy,
	// route limiter, proof adapter, and workload verifier.
	aliases := make(platformbootstrap.Routes, 0, len(registered))
	for _, route := range registered {
		legacy := route
		if legacy.RateLimit > 0 && legacy.RateLimitKey == "" {
			legacy.RateLimitKey = route.Method + " " + route.Pattern
		}
		switch {
		case strings.HasPrefix(route.Pattern, "/identity/public/"):
			legacy.Pattern = strings.Replace(route.Pattern, "/identity/public/", "/identity/restricted/", 1)
		case strings.HasPrefix(route.Pattern, "/identity/protected/"):
			legacy.Pattern = strings.Replace(route.Pattern, "/identity/protected/", "/identity/restricted/", 1)
		default:
			continue
		}
		legacy.Access = platformbootstrap.Restricted
		legacy.Exposure = platformbootstrap.Internal
		legacy.Policy.RequireWorkload = true
		legacy.Policy.RequireAuthorization = false
		// School validates browser Origin/CSRF before issuing the signed internal
		// workload request. The restricted alias uses workload proof instead.
		legacy.Policy.RequireCSRF = false
		if route.Policy.RequireActor {
			legacy.Policy.AuthorizationRoute = route.Method + " " + route.Pattern
		}
		legacy.WorkloadVerifier = verifier
		aliases = append(aliases, legacy)
	}
	return append(registered, aliases...)
}
