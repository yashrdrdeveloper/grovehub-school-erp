// Package impl composes normalized account operations.
package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account"
	"grovehub/services/identity/internal/app/services/account/operations/get"
	"grovehub/services/identity/internal/app/services/account/operations/search"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Service
type Service struct {
	search search.Operation
	get    get.Operation
}

var _ account.Reader = (*Service)(nil)

func New(getOperation get.Operation, searchOperation search.Operation) account.Reader {
	return &Service{search: searchOperation, get: getOperation}
}

func (service *Service) Search(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Account], error) {
	if utils.IsNull(service) || utils.IsNull(service.search) {
		return coresearch.Result[dto.Account]{}, authorization.ErrUnavailable
	}
	return service.search.Execute(ctx, request)
}

func (service *Service) Get(ctx context.Context, id string) (dto.Account, error) {
	if utils.IsNull(service) || utils.IsNull(service.get) {
		return dto.Account{}, authorization.ErrUnavailable
	}
	return service.get.Execute(ctx, id)
}
