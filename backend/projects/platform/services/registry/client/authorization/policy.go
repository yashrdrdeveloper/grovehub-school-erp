package authorization

import (
	"context"
	"net/http"

	platformauthorization "grovehub/libs/platform/authorization"
)

// These aliases are a migration boundary while remaining consumers move to the
// Platform library. No verification logic is implemented in the Registry client.
type (
	Request     = platformauthorization.Request
	Verifier    = platformauthorization.Verifier
	HTTPPolicy  = platformauthorization.HTTPPolicy
	RoutePolicy = platformauthorization.RoutePolicy
)

func AuthorizeHTTP(ctx context.Context, r *http.Request, verifier Verifier, policy HTTPPolicy) (context.Context, error) {
	return platformauthorization.AuthorizeHTTP(ctx, r, verifier, policy)
}

func Protect(verifier Verifier, policy RoutePolicy, next http.Handler) http.Handler {
	return platformauthorization.Protect(verifier, policy, next)
}
