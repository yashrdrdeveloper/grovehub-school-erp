package tenant

import (
	"context"

	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/tenant"
)

type (
	GetRequest = dto.GetRequest
	CreateRequest = dto.CreateRequest
	StatusRequest = dto.StatusRequest
	Params = dto.Params
	ProjectParams = dto.ProjectParams
	CreateInput = dto.CreateInput
	StatusInput = dto.StatusInput
	Response = dto.Response
	Status = status.Status
)

const (
	Active = status.Active
	Disabled = status.Disabled
)

// Client preserves the restricted HTTP authorization and validation boundary.
// @Client tenantClient
type Client interface {
	// @RequestLine GET /restricted/projects/{projectId}/tenants/{tenantId}
	Get(ctx context.Context, input dto.GetRequest) (dto.Response, error)

	// @RequestLine POST /restricted/projects/{projectId}/tenants
	Create(ctx context.Context, input dto.CreateRequest) (dto.Response, error)

	// @RequestLine PATCH /restricted/projects/{projectId}/tenants/{tenantId}/status
	ChangeStatus(ctx context.Context, input dto.StatusRequest) (dto.Response, error)
}
