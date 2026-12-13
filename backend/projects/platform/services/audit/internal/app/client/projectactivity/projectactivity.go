package projectactivity

import (
	"context"

	"grovehub/libs/core/request"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
)

// @Client projectActivityClient
type Client interface {
	// @RequestLine POST /restricted/projects/{projectId}/activities
	Write(ctx context.Context, input dto.WriteRequest) (request.Empty, error)
	// @RequestLine POST /restricted/projects/{projectId}/activities/search
	Search(ctx context.Context, input dto.SearchRequest) (dto.SearchPage, error)
}
