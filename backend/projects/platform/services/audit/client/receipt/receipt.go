package receipt

import (
	"context"

	"grovehub/libs/core/request"
	dto "grovehub/services/audit/internal/app/dto/receipt"
)

type (
	Input         = dto.Input
	Response      = dto.Response
	Params        = dto.Params
	GetParams     = dto.GetParams
	WriteRequest  = dto.WriteRequest
	GetRequest    = dto.GetRequest
	SearchInput   = dto.SearchInput
	SearchRequest = dto.SearchRequest
	SearchPage    = dto.SearchPage
	Empty         = request.Empty
)

// Client dispatches tenant receipt requests through authenticated HTTP routes.
// @Client receiptClient
type Client interface {
	// @RequestLine POST /restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts
	Write(ctx context.Context, input dto.WriteRequest) (request.Empty, error)

	// @RequestLine GET /restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts/{executionId}
	Get(ctx context.Context, input dto.GetRequest) (dto.Response, error)

	// @RequestLine POST /restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts/search
	Search(ctx context.Context, input dto.SearchRequest) (dto.SearchPage, error)
}
