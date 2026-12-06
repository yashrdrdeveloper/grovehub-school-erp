package routes

import (
	"fmt"
	"strings"

	"grovehub/libs/platform/bootstrap/internal/src/constants"
	"grovehub/libs/platform/bootstrap/internal/src/contracts"
)

func Validate(routes contracts.Routes) error {
	seen := make(map[string]string, len(routes))
	for _, route := range routes {
		if route.Service == "" || route.Method == "" || route.Pattern == "" || route.Handler == nil {
			return contracts.ErrMissingRoute
		}
		if route.Access != constants.Public && route.Access != constants.Protected && route.Access != constants.Restricted {
			return fmt.Errorf("%w: invalid access %q for %s %s", contracts.ErrMissingRoute, route.Access, route.Method, route.Pattern)
		}
		if route.Exposure != constants.External && route.Exposure != constants.Internal {
			return fmt.Errorf("%w: invalid exposure %q for %s %s", contracts.ErrMissingRoute, route.Exposure, route.Method, route.Pattern)
		}
		if route.Access == constants.Restricted && route.Exposure != constants.Internal {
			return fmt.Errorf("%w: restricted route must be internal: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		policy := route.Policy
		if policy.Capability != "" {
			if policy.TargetScope == "" || (policy.TargetScope != "PLATFORM" && policy.TargetScope != "PROJECT" && policy.TargetScope != "TENANT") {
				return fmt.Errorf("%w: capability has invalid target scope: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetScope == "TENANT" && (policy.TargetProjectSource == "" || policy.TargetTenantSource == "") {
				// Tenant routes with an actor-derived target may omit path bindings.
				if !policy.RequireActor {
					return fmt.Errorf("%w: tenant capability lacks target sources: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
				}
			}
			if policy.TargetScope == "PLATFORM" && (policy.TargetProjectSource != "" || policy.TargetTenantSource != "") {
				return fmt.Errorf("%w: platform capability has scoped target sources: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetProjectSource != "" && !strings.Contains(route.Pattern, "{"+policy.TargetProjectSource+"}") {
				return fmt.Errorf("%w: project target source is not a route parameter: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if policy.TargetTenantSource != "" && !strings.Contains(route.Pattern, "{"+policy.TargetTenantSource+"}") {
				return fmt.Errorf("%w: tenant target source is not a route parameter: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
		}
		if route.Policy.RequireWorkload {
			if route.WorkloadVerifier == nil {
				return fmt.Errorf("%w: workload route lacks owner verifier: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
			if (route.Policy.Capability == "") != (route.Policy.TargetScope == "") {
				return fmt.Errorf("%w: workload route has incomplete capability target: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
			}
		}
		if policy.RequireAuthorization && (route.Access != constants.Protected || !policy.RequireActor || policy.Capability == "") {
			return fmt.Errorf("%w: authorization requirement is invalid for route access: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		if route.Policy.RequireIdentityProof && (route.Policy.IdentityProofTarget == "" || route.IdentityProofAdapter == nil) {
			return fmt.Errorf("%w: identity proof route lacks owner adapter: %s %s", contracts.ErrMissingRoute, route.Method, route.Pattern)
		}
		key := route.Method + " " + route.Pattern
		if owner, exists := seen[key]; exists {
			return fmt.Errorf("%w: %s is registered by %s and %s", contracts.ErrDuplicateRoute, key, owner, route.Service)
		}
		seen[key] = route.Service
	}
	return nil
}
