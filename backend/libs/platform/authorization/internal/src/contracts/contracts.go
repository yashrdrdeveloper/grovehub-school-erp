package contracts

import (
	"context"
	"net/http"
	"strings"

	"grovehub/libs/platform/scope"
)

// Request is constructed by a trusted provider-owned route policy. Target and
// capability must never be selected solely by an unverified token or header.
type Request struct {
	Token               string
	Target              scope.Target
	Capability          string
	Method              string
	RequestURI          string
	AllowInactiveTarget bool
	RequireDelegation   bool
}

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
