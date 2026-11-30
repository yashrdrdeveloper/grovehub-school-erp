package provider

import (
	"context"
	"net/http"
	"strings"

	"grovehub/libs/platform/authorization/internal/src/contracts"
	"grovehub/libs/platform/scope"
)

// AuthorizeHTTP independently verifies the workload on every request. It
// never falls back to a legacy credential or a pre-existing execution context.
func AuthorizeHTTP(ctx context.Context, r *http.Request, verifier contracts.Verifier, policy contracts.HTTPPolicy) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil || verifier == nil ||
		scope.ValidateTarget(policy.Target) != nil ||
		policy.Capability == "" || strings.TrimSpace(policy.Capability) != policy.Capability ||
		r.Method == "" || r.URL.RequestURI() == "" ||
		len(r.Header.Values("Cookie")) != 0 || len(r.Header.Values("X-GH-Identity-Proof")) != 0 {
		return nil, scope.ErrDenied
	}

	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return nil, scope.ErrDenied
	}
	scheme, token, ok := strings.Cut(values[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" || strings.ContainsAny(token, " \t\r\n,") {
		return nil, scope.ErrDenied
	}

	verified, err := verifier.Verify(ctx, contracts.Request{
		Token:               token,
		Target:              policy.Target,
		Capability:          policy.Capability,
		Method:              r.Method,
		RequestURI:          r.URL.RequestURI(),
		AllowInactiveTarget: policy.AllowInactiveTarget,
	})
	if err != nil || verified == nil || verified.Err() != nil || ctx.Err() != nil {
		return nil, scope.ErrDenied
	}

	execution, err := scope.Require(verified, policy.Target, policy.Capability)
	if err != nil || scope.ValidateExecution(execution) != nil || execution.PrincipalType != scope.Workload {
		return nil, scope.ErrDenied
	}

	return verified, nil
}

// Protect wraps a service-owned handler after ServeMux has bound path values.
// Only workload authorization is supported; actor delegation requires a
// separate identity proof and must not use this middleware.
func Protect(verifier contracts.Verifier, policy contracts.RoutePolicy, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !registeredRestrictedRoute(r) || next == nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		resolved, err := policy.Resolve(r)
		if err != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		verified, err := AuthorizeHTTP(r.Context(), r, verifier, resolved)
		if err != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(verified))
	})
}

func registeredRestrictedRoute(r *http.Request) bool {
	if r == nil {
		return false
	}
	method, path, ok := strings.Cut(r.Pattern, " ")
	if !ok || method != r.Method || !strings.HasPrefix(path, "/") {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	return len(parts) >= 3 && parts[0] != "" && parts[1] == "restricted"
}
