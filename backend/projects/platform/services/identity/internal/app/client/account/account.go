package account

import (
	"context"

	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/account"
)

// @Client identityAccountClient
type Client interface {
	// @RequestLine GET /restricted/accounts/{accountId}
	Get(ctx context.Context, request dto.GetRequest) (dto.Account, error)
	// @RequestLine POST /restricted/accounts/search
	Search(ctx context.Context, request dto.SearchRequest) (coresearch.Result[dto.Account], error)
}
