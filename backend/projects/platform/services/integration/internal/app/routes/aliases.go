package routes

import (
	"context"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"net/http"
	"strings"
)

func WithAliases(registered platformbootstrap.Routes, verifier func(context.Context, *http.Request, platformbootstrap.RoutePolicy) (context.Context, error)) platformbootstrap.Routes {

	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = verifier
		}
		if registered[index].Access == platformbootstrap.Restricted && registered[index].Policy.RequireActor && registered[index].Policy.AuthorizationRoute == "" {
			canonical := strings.Replace(registered[index].Pattern, "/restricted/", "/protected/", 1)
			registered[index].Policy.AuthorizationRoute = registered[index].Method + " " + canonical
		}
	}
	aliases := make(platformbootstrap.Routes, 0, len(registered))
	for _, route := range registered {
		legacy := route
		if legacy.RateLimit > 0 && legacy.RateLimitKey == "" {
			legacy.RateLimitKey = route.Method + " " + route.Pattern
		}
		switch {
		case strings.HasPrefix(route.Pattern, "/integrations/public/"):
			legacy.Pattern = strings.Replace(route.Pattern, "/integrations/public/", "/integrations/restricted/", 1)
		case strings.HasPrefix(route.Pattern, "/integrations/protected/"):
			legacy.Pattern = strings.Replace(route.Pattern, "/integrations/protected/", "/integrations/restricted/", 1)
		default:
			continue
		}
		legacy.Access = platformbootstrap.Restricted
		legacy.Exposure = platformbootstrap.Internal
		legacy.Policy.RequireWorkload = true
		legacy.Policy.RequireAuthorization = false
		// The School edge validates browser CSRF before producing workload auth.
		legacy.Policy.RequireCSRF = false
		legacy.WorkloadVerifier = verifier
		aliases = append(aliases, legacy)
	}
	return append(registered, aliases...)
}
