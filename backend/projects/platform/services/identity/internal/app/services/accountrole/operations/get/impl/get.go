package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/accountrole/operations/get"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/accountrole"
)

type Operation struct {
	repository repo.Repository
	authorizer authorization.Service
	validator  validator.Validator
}

var _ get.Operation = (*Operation)(nil)

func New(repository repo.Repository, authorizer authorization.Service, validation validator.Validator) get.Operation {
	return &Operation{repository: repository, authorizer: authorizer, validator: validation}
}

func (service *Operation) Execute(ctx context.Context, accountID string) (repo.Assignment, error) {
	if utils.IsNull(ctx) {
		return repo.Assignment{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return repo.Assignment{}, err
	}
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.authorizer) || utils.IsNull(service.validator) {
		return repo.Assignment{}, authorization.ErrUnavailable
	}
	if err := service.authorizer.Require(ctx, authconstants.AccountRoleView); err != nil {
		return repo.Assignment{}, err
	}
	validated, err := coreannotation.Process(dto.GetRequest{Params: dto.ByID{AccountID: accountID}}, service.validator.GetRules())
	if err != nil {
		return repo.Assignment{}, err
	}
	return service.repository.Find(ctx, actor.TenantID, validated.Params.AccountID)
}
