package projectactivity

import (
	"context"

	"grovehub/libs/core/request"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
)

type (
	Input         = dto.Input
	Response      = dto.Response
	Params        = dto.Params
	SearchInput   = dto.SearchInput
	SearchPage    = dto.SearchPage
	WriteRequest  = dto.WriteRequest
	SearchRequest = dto.SearchRequest
	Empty         = request.Empty
)

// Client dispatches project activity requests through authenticated HTTP routes.
// @Client projectActivityClient
type Client interface {
	// @RequestLine POST /restricted/projects/{projectId}/activities
	Write(ctx context.Context, input dto.WriteRequest) (request.Empty, error)

	// @RequestLine POST /restricted/projects/{projectId}/activities/search
	Search(ctx context.Context, input dto.SearchRequest) (dto.SearchPage, error)
}
