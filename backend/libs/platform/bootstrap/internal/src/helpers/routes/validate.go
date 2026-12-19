package routes

import (
	"fmt"
	"net/http"
	"strings"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/bootstrap/internal/src/constants"
	"grovehub/libs/platform/bootstrap/internal/src/contracts"
)

func Validate(routes contracts.Routes) error {
	seen := make(map[string]string, len(routes))
	byPattern := make(map[string]contracts.Route, len(routes))
	type quota struct {
		service string
		method  string
		path    string
		limit   int
	}
	quotas := make(map[string]quota)
	combined := http.NewServeMux()
	external := http.NewServeMux()
	internal := http.NewServeMux()
	for _, route := range routes {
		if route.Service == "" || route.Method == "" || route.Pattern == "" || utils.IsNull(route.Handler) {
			return contracts.ErrMissingRoute
		}
		if !validMethod(route.Method) {
			return fmt.Errorf("%w: invalid HTTP method %q for %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if route.Access != constants.Public && route.Access != constants.Protected && route.Access != constants.Restricted {
			return fmt.Errorf("%w: invalid access %q for %s %s", contracts.ErrMissingRoute, route.Access, route.Method, route.Pattern)
		}
		if route.Exposure != constants.External && route.Exposure != constants.Internal {
			return fmt.Errorf("%w: invalid exposure %q for %s %s", contracts.ErrMissingRoute, route.Exposure, route.Method, route.Pattern)
		}
		policy := route.Policy
		if route.Access == constants.Restricted && route.Exposure != constants.Internal {
			return fmt.Errorf("%w: restricted route must be internal: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if route.Access == constants.Protected && policy.RequireWorkload {
			return fmt.Errorf("%w: protected route cannot combine session and workload authentication: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if route.Access == constants.Restricted && policy.RequireCSRF {
			return fmt.Errorf("%w: restricted workload route cannot require browser CSRF: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if policy.RequireActor && route.Access == constants.Public {
			return fmt.Errorf("%w: public route cannot require an actor: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if policy.Capability != "" {
			if policy.TargetScope == "" || (policy.TargetScope != "PLATFORM" && policy.TargetScope != "PROJECT" && policy.TargetScope != "TENANT") {
				return fmt.Errorf("%w: capability has invalid target scope: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetScope == "TENANT" && (policy.TargetProjectSource == "" || policy.TargetTenantSource == "") && !policy.RequireActor {
				return fmt.Errorf("%w: tenant capability lacks target sources: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetScope == "TENANT" && ((policy.TargetProjectSource == "") != (policy.TargetTenantSource == "")) {
				return fmt.Errorf("%w: tenant capability has incomplete target bindings: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetProjectSource != "" && policy.TargetProjectSource == policy.TargetTenantSource {
				return fmt.Errorf("%w: capability target bindings must be distinct: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetScope == "PLATFORM" && (policy.TargetProjectSource != "" || policy.TargetTenantSource != "") {
				return fmt.Errorf("%w: platform capability has scoped target sources: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetScope == "PROJECT" && policy.TargetTenantSource != "" {
				return fmt.Errorf("%w: project capability cannot bind a tenant path source: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetProjectSource != "" && !hasPathParameter(route.Pattern, policy.TargetProjectSource) {
				return fmt.Errorf("%w: project target source is not a route parameter: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetTenantSource != "" && !hasPathParameter(route.Pattern, policy.TargetTenantSource) {
				return fmt.Errorf("%w: tenant target source is not a route parameter: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
		} else if policy.TargetScope != "" || policy.TargetProjectSource != "" || policy.TargetTenantSource != "" {
			return fmt.Errorf("%w: target binding requires a capability: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if policy.RequireWorkload {
			if utils.IsNull(route.WorkloadVerifier) {
				return fmt.Errorf("%w: workload route lacks owner verifier: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.RequireProvider {
				if policy.Capability != "" || policy.TargetScope != "" || policy.TargetProjectSource != "" || policy.TargetTenantSource != "" || policy.RequireActor || policy.RequireAuthorization || policy.RequireIdentityProof || policy.RequireCSRF {
					return fmt.Errorf("%w: provider authentication cannot include Registry authorization metadata: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
				}
			} else if policy.Capability == "" || policy.TargetScope == "" {
				return fmt.Errorf("%w: workload route has incomplete capability target: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
		} else if policy.RequireProvider {
			return fmt.Errorf("%w: provider authentication requires an owner workload verifier: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if policy.RequireAuthorization && (route.Access != constants.Protected || !policy.RequireActor || policy.Capability == "") {
			return fmt.Errorf("%w: authorization requirement is invalid for route access: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if policy.RequireIdentityProof && (policy.IdentityProofTarget == "" || route.IdentityProofAdapter == nil) {
			return fmt.Errorf("%w: identity proof route lacks owner adapter: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if !policy.RequireIdentityProof && policy.IdentityProofTarget != "" {
			return fmt.Errorf("%w: identity proof target has no proof requirement: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if policy.AuthorizationRoute != "" {
			method, pattern, ok := strings.Cut(policy.AuthorizationRoute, " ")
			if !ok || !validMethod(method) || !strings.HasPrefix(pattern, "/") || route.Access != constants.Restricted || !policy.RequireWorkload || !policy.RequireActor {
				return fmt.Errorf("%w: invalid canonical delegated authorization route: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
		}
		if route.RateLimit < 0 {
			return fmt.Errorf("%w: route rate limit cannot be negative: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if route.RateLimitKey != "" && (route.RateLimit == 0 || strings.TrimSpace(route.RateLimitKey) != route.RateLimitKey || strings.ContainsRune(route.RateLimitKey, '\x00')) {
			return fmt.Errorf("%w: invalid rate-limit key: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if route.RateLimitKey != "" {
			current := quota{service: route.Service, method: route.Method, path: quotaPath(route.Pattern), limit: route.RateLimit}
			if previous, exists := quotas[route.RateLimitKey]; exists && previous != current {
				return fmt.Errorf("%w: shared rate-limit key has incompatible owner, method, or limit: %q", contracts.ErrMissingRoute, route.RateLimitKey)
			}
			quotas[route.RateLimitKey] = current
		}
		key := route.Method + " " + route.Pattern
		if owner, exists := seen[key]; exists {
			return fmt.Errorf("%w: %s is registered by %s and %s", contracts.ErrDuplicateRoute, key, owner, route.Service)
		}
		seen[key] = route.Service
		byPattern[key] = route
		if err := registerPattern(combined, key, route); err != nil {
			return err
		}
		exposure := external
		if route.Exposure == constants.Internal {
			exposure = internal
		}
		if err := registerPattern(exposure, key, route); err != nil {
			return err
		}
	}
	for _, route := range routes {
		if route.Policy.AuthorizationRoute == "" {
			continue
		}
		canonical, exists := byPattern[route.Policy.AuthorizationRoute]
		if exists {
			if canonical.Service != route.Service || canonical.Method != route.Method ||
				canonical.Access != constants.Protected || !canonical.Policy.RequireActor || !canonical.Policy.RequireAuthorization ||
				canonical.Policy.AuthorizationRoute != "" || !route.Policy.RequireWorkload || !route.Policy.RequireActor ||
				canonical.Policy.Capability != route.Policy.Capability || canonical.Policy.TargetScope != route.Policy.TargetScope ||
				canonical.Policy.TargetProjectSource != route.Policy.TargetProjectSource || canonical.Policy.TargetTenantSource != route.Policy.TargetTenantSource {
				return fmt.Errorf("%w: delegated alias does not target an authorized protected route: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
		} else {
			legacyPattern := strings.Replace(route.Pattern, "/restricted/", "/protected/", 1)
			if route.Access != constants.Restricted || route.Exposure != constants.Internal || !route.Policy.RequireWorkload || !route.Policy.RequireActor ||
				legacyPattern == route.Pattern || route.Policy.AuthorizationRoute != route.Method+" "+legacyPattern {
				return fmt.Errorf("%w: delegated route must bind to its protected authorization policy: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
		}
		if route.RateLimit != canonical.RateLimit || route.RateLimitKey != canonical.RateLimitKey {
			return fmt.Errorf("%w: delegated alias must preserve canonical rate limit: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
	}
	return nil
}

func registerPattern(mux *http.ServeMux, pattern string, route contracts.Route) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%w: conflicting or invalid ServeMux pattern %q for service %q: %v", contracts.ErrDuplicateRoute, pattern, route.Service, recovered)
		}
	}()
	mux.Handle(pattern, route.Handler)
	return nil
}

func validMethod(method string) bool {
	if method == "" {
		return false
	}
	for _, char := range method {
		if !(char >= 'A' && char <= 'Z') && !(char >= '0' && char <= '9') && !strings.ContainsRune("!#$%&'*+-.^_`|~", char) {
			return false
		}
	}
	return true
}

func hasPathParameter(pattern, name string) bool {
	return strings.Contains(pattern, "{"+name+"}") || strings.Contains(pattern, "{"+name+"...")
}

func quotaPath(pattern string) string {
	for _, tier := range []string{"public", "protected", "restricted"} {
		if strings.Contains(pattern, "/"+tier+"/") {
			return strings.Replace(pattern, "/"+tier+"/", "/restricted/", 1)
		}
	}
	return pattern
}
