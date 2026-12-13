package tenant

import (
	"context"

	dto "grovehub/services/registry/internal/app/dto/tenant"
)

// @Client tenantClient
type Client interface {
	// @RequestLine GET /restricted/projects/{projectId}/tenants/{tenantId}
	Get(ctx context.Context, input dto.GetRequest) (dto.Response, error)
	// @RequestLine POST /restricted/projects/{projectId}/tenants
	Create(ctx context.Context, input dto.CreateRequest) (dto.Response, error)
	// @RequestLine PATCH /restricted/projects/{projectId}/tenants/{tenantId}/status
	ChangeStatus(ctx context.Context, input dto.StatusRequest) (dto.Response, error)
}
