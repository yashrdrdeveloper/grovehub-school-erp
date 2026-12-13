package project

import (
	"context"

	dto "grovehub/services/registry/internal/app/dto/project"
)

// @Client projectClient
type Client interface {
	// @RequestLine GET /restricted/projects/{projectId}
	Get(ctx context.Context, input dto.GetRequest) (dto.Response, error)
	// @RequestLine POST /restricted/projects
	Create(ctx context.Context, input dto.CreateRequest) (dto.Response, error)
	// @RequestLine PATCH /restricted/projects/{projectId}/status
	ChangeStatus(ctx context.Context, input dto.StatusRequest) (dto.Response, error)
}
