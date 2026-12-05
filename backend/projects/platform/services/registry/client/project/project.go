package project

import (
	"context"

	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/project"
)

type (
	GetRequest = dto.GetRequest
	CreateRequest = dto.CreateRequest
	StatusRequest = dto.StatusRequest
	Params = dto.Params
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
// @Client projectClient
type Client interface {
	// @RequestLine GET /restricted/projects/{projectId}
	Get(ctx context.Context, input dto.GetRequest) (dto.Response, error)

	// @RequestLine POST /restricted/projects
	Create(ctx context.Context, input dto.CreateRequest) (dto.Response, error)

	// @RequestLine PATCH /restricted/projects/{projectId}/status
	ChangeStatus(ctx context.Context, input dto.StatusRequest) (dto.Response, error)
}
