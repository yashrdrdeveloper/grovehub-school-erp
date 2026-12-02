// Package impl composes normalized account operations.
package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/account"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/account/operations/get"
	getimpl "grovehub/services/identity/internal/app/services/account/operations/get/impl"
	"grovehub/services/identity/internal/app/services/account/operations/search"
	searchimpl "grovehub/services/identity/internal/app/services/account/operations/search/strategies/impl"
	accountvalidator "grovehub/services/identity/internal/app/validators/account"
)

// @Service
type Service struct {
	search search.Operation
	get    get.Operation
}

var _ ReadOperations = (*Service)(nil)

func New(reader accountrepo.Reader, mapper accountmapper.Mapper, validator accountvalidator.Validator) ReadOperations {
	return &Service{
		search: search.New(searchimpl.New(reader, mapper, validator)),
		get:    getimpl.New(reader, mapper),
	}
}

func (service *Service) Search(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Account], error) {
	return service.search.Execute(ctx, request)
}

func (service *Service) Get(ctx context.Context, id string) (dto.Account, error) {
	return service.get.Execute(ctx, id)
}
