package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/accountrole/operations/get"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/accountrole"
)

type Operation struct {
	repository repo.Repository
	authorizer authorization.Service
}

var _ get.Operation = (*Operation)(nil)

func New(repository repo.Repository, authorizer authorization.Service) get.Operation {
	return &Operation{repository: repository, authorizer: authorizer}
}

func (service *Operation) Execute(ctx context.Context, accountID string) (repo.Assignment, error) {
	if utils.IsNull(ctx) {
		return repo.Assignment{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return repo.Assignment{}, err
	}
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.authorizer) {
		return repo.Assignment{}, authorization.ErrUnavailable
	}
	if err := service.authorizer.Require(ctx, permission.AccountRoleView); err != nil {
		return repo.Assignment{}, err
	}
	id, err := validator.NormalizeID(accountID)
	if err != nil {
		return repo.Assignment{}, err
	}
	return service.repository.Find(ctx, actor.TenantID, id)
}
