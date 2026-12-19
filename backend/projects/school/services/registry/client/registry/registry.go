// Package registry exposes School Registry operations to other School services.
package registry

import (
	"context"

	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

// @Client schoolRegistryClient
type Client interface {
	// @RequestLine GET /restricted/registry/projects/{projectId}
	GetProject(ctx context.Context, input project.GetRequest) (project.Response, error)
	// @RequestLine PATCH /restricted/registry/projects/{projectId}/status
	ChangeProjectStatus(ctx context.Context, input project.StatusRequest) (project.Response, error)
	// @RequestLine GET /restricted/registry/projects/{projectId}/tenants/{tenantId}
	GetTenant(ctx context.Context, input tenant.GetRequest) (tenant.Response, error)
	// @RequestLine POST /restricted/registry/projects/{projectId}/tenants
	CreateTenant(ctx context.Context, input tenant.CreateRequest) (tenant.Response, error)
	// @RequestLine PATCH /restricted/registry/projects/{projectId}/tenants/{tenantId}/status
	ChangeTenantStatus(ctx context.Context, input tenant.StatusRequest) (tenant.Response, error)
}
