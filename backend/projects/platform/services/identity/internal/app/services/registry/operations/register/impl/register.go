package impl

import (
	"context"

	"grovehub/libs/core/utils"
	repo "grovehub/services/identity/internal/app/repository/registry"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registry"
	"grovehub/services/identity/internal/app/services/registry/helpers"
	"grovehub/services/identity/internal/app/services/registry/operations/register"
)

type Operation struct {
	repository repo.Repository
}

var _ register.Operation = (*Operation)(nil)

func New(repository repo.Repository) register.Operation {
	return &Operation{repository: repository}
}

func (operation *Operation) Execute(ctx context.Context, request registry.Request) (repo.Result, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.repository) {
		return repo.Result{}, authorization.ErrUnavailable
	}
	batch, err := helpers.PrepareBatch(request)
	if err != nil {
		return repo.Result{}, err
	}
	return operation.repository.Register(ctx, batch)
}
