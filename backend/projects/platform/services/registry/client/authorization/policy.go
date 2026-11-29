package authorization

import (
	"context"
	"net/http"
	"strings"

	"grovehub/libs/platform/scope"
)

// Verifier is the narrow live authorization dependency for service providers.
// It deliberately excludes tenant directory and management operations.
type Verifier interface {
	Verify(context.Context, Request) (context.Context, error)
}

// HTTPPolicy is selected by the service that owns the route, never by
// caller headers, token claims or decoded request data.
type HTTPPolicy struct {
	Target              scope.Target
	Capability          string
	AllowInactiveTarget bool
}

// AuthorizeHTTP independently verifies the workload on every request. It
// never falls back to a legacy credential or a pre-existing execution context.
func AuthorizeHTTP(ctx context.Context, r *http.Request, verifier Verifier, policy HTTPPolicy) (context.Context, error) {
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

	verified, err := verifier.Verify(ctx, Request{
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

// RoutePolicy describes a restricted provider operation. Bindings refer to
// actual net/http ServeMux path parameters. A fixed project is permitted
// only for an explicitly single-project provider deployment.
type RoutePolicy struct {
	Capability          string
	Level               scope.Level
	ProjectParam        string
	TenantParam         string
	FixedProjectID      string
	AllowInactiveTarget bool
}

func (p RoutePolicy) Resolve(r *http.Request) (HTTPPolicy, error) {
	if r == nil || p.Capability == "" || strings.TrimSpace(p.Capability) != p.Capability {
		return HTTPPolicy{}, scope.ErrDenied
	}
	target := scope.Target{Level: p.Level}
	switch p.Level {
	case scope.Platform:
		if p.ProjectParam != "" || p.TenantParam != "" || p.FixedProjectID != "" || p.AllowInactiveTarget {
			return HTTPPolicy{}, scope.ErrDenied
		}
	case scope.Project, scope.Tenant:
		if (p.ProjectParam == "") == (p.FixedProjectID == "") {
			return HTTPPolicy{}, scope.ErrDenied
		}
		target.ProjectID = p.FixedProjectID
		if p.ProjectParam != "" {
			target.ProjectID = r.PathValue(p.ProjectParam)
		}
		if p.Level == scope.Tenant {
			if p.TenantParam == "" || p.TenantParam == p.ProjectParam {
				return HTTPPolicy{}, scope.ErrDenied
			}
			target.TenantID = r.PathValue(p.TenantParam)
		} else if p.TenantParam != "" {
			return HTTPPolicy{}, scope.ErrDenied
		}
	default:
		return HTTPPolicy{}, scope.ErrDenied
	}
	if scope.ValidateTarget(target) != nil {
		return HTTPPolicy{}, scope.ErrDenied
	}

	return HTTPPolicy{
		Target: target, Capability: p.Capability, AllowInactiveTarget: p.AllowInactiveTarget,
	}, nil
}

// Protect wraps a service-owned handler after ServeMux has bound path values.
// Only workload authorization is supported; actor delegation requires a
// separate identity proof and must not use this middleware.
func Protect(verifier Verifier, policy RoutePolicy, next http.Handler) http.Handler {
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
