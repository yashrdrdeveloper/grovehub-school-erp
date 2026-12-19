package routes

import (
	"context"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"net/http"
	"strings"
)

func WithAliases(registered platformbootstrap.Routes, verifier func(context.Context, *http.Request, platformbootstrap.RoutePolicy) (context.Context, error)) platformbootstrap.Routes {

	aliases := make(platformbootstrap.Routes, 0, 1)
	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = verifier
		}
		if registered[index].Access == platformbootstrap.Restricted && registered[index].Policy.RequireActor && registered[index].Policy.AuthorizationRoute == "" {
			canonical := strings.Replace(registered[index].Pattern, "/restricted/", "/protected/", 1)
			registered[index].Policy.AuthorizationRoute = registered[index].Method + " " + canonical
		}
		if registered[index].Method != http.MethodPost || registered[index].Pattern != "/audit/protected/search" {
			continue
		}
		legacy := registered[index]
		if legacy.RateLimit > 0 && legacy.RateLimitKey == "" {
			legacy.RateLimitKey = legacy.Method + " " + legacy.Pattern
		}
		legacy.Pattern = strings.Replace(legacy.Pattern, "/protected/", "/restricted/", 1)
		legacy.Access = platformbootstrap.Restricted
		legacy.Exposure = platformbootstrap.Internal
		legacy.Policy.RequireWorkload = true
		legacy.Policy.RequireAuthorization = false
		// The internal alias authenticates a delegated actor with signed workload
		// credentials; browser CSRF is enforced at the School edge.
		legacy.Policy.RequireCSRF = false
		legacy.WorkloadVerifier = verifier
		aliases = append(aliases, legacy)
	}
	return append(registered, aliases...)
}
