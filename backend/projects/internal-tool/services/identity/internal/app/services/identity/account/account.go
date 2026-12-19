// Package account defines Internal Tool Identity account use cases.
package account

import (
	"context"

	"grovehub/libs/core/search"
	accountdto "grovehub/services/identity/client/account/dto"
)

type Service interface {
	Create(context.Context, accountdto.CreateContract) (accountdto.CreateResult, error)
	Get(context.Context, accountdto.GetRequest) (accountdto.Account, error)
	Search(context.Context, accountdto.SearchRequest) (search.Result[accountdto.Account], error)
}
