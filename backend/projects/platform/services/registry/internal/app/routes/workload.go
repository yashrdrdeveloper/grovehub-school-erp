package routes

import (
	"context"
	"net/http"
	"strings"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	registrycapability "grovehub/services/registry/internal/app/constants/authorization"
)

// WithWorkloadVerifier binds Registry's generated route policies to its
// authorization provider. The policy, including target bindings, comes from
// Registry's route annotations rather than caller-controlled request data.
func WithWorkloadVerifier(registered platformbootstrap.Routes, verifier authorization.Verifier) platformbootstrap.Routes {
	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = func(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
				if ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil || verifier == nil || policy.Capability == "" {
					return nil, coregateway.ErrWorkloadDenied
				}
				target := scope.Target{}
				switch scope.Level(policy.TargetScope) {
				case scope.Platform:
					target.Level = scope.Platform
				case scope.Project:
					target = scope.Target{Level: scope.Project, ProjectID: routePathValue(request, policy.TargetProjectSource)}
				case scope.Tenant:
					target = scope.Target{
						Level: scope.Tenant,
						ProjectID: routePathValue(request, policy.TargetProjectSource),
						TenantID:  routePathValue(request, policy.TargetTenantSource),
					}
				default:
					return nil, coregateway.ErrWorkloadDenied
				}
				if scope.ValidateTarget(target) != nil {
					return nil, coregateway.ErrWorkloadDenied
				}
				allowInactive := policy.Capability == registrycapability.ProjectStatus || policy.Capability == registrycapability.TenantStatus
				verified, err := authorization.AuthorizeHTTP(ctx, request, verifier, authorization.HTTPPolicy{
					Target: target, Capability: policy.Capability, AllowInactiveTarget: allowInactive,
				})
				if err != nil {
					return nil, coregateway.ErrWorkloadDenied
				}
				return verified, nil
			}
		}
	}
	return registered
}

// The shared gateway dispatches an already-matched route directly and does not
// populate net/http ServeMux path values. Read only named placeholders from its
// canonical matched pattern, requiring every literal segment to match exactly.
func routePathValue(request *http.Request, name string) string {
	if request == nil || request.URL == nil || name == "" {
		return ""
	}
	_, pattern, ok := strings.Cut(request.Pattern, " ")
	if !ok {
		return ""
	}
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(request.URL.Path, "/"), "/")
	if len(patternParts) != len(pathParts) {
		return ""
	}
	for index, part := range patternParts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			if strings.TrimSuffix(strings.TrimPrefix(part, "{"), "}") == name {
				return pathParts[index]
			}
			continue
		}
		if part != pathParts[index] {
			return ""
		}
	}
	return ""
}
