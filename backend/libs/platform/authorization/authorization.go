// Package authorization exposes reusable workload authorization contracts and
// provider-owned HTTP policy. Live credential and grant verification is supplied
// by the caller; this library never accesses Registry persistence.
package authorization

import (
	"context"
	"net/http"

	"grovehub/libs/platform/authorization/internal/src/contracts"
	"grovehub/libs/platform/authorization/internal/src/operations/handler"
	"grovehub/libs/platform/authorization/internal/src/operations/provider"
)

type (
	Request     = contracts.Request
	Verifier    = contracts.Verifier
	HTTPPolicy  = contracts.HTTPPolicy
	RoutePolicy = contracts.RoutePolicy
	TokenSource = handler.TokenSource
)

func AuthorizeHTTP(ctx context.Context, r *http.Request, verifier Verifier, policy HTTPPolicy) (context.Context, error) {
	return provider.AuthorizeHTTP(ctx, r, verifier, policy)
}

func Protect(verifier Verifier, policy RoutePolicy, next http.Handler) http.Handler {
	return provider.Protect(verifier, policy, next)
}

func AuthenticatedHandler(destination http.Handler, source TokenSource) http.Handler {
	return handler.AuthenticatedHandler(destination, source)
}
