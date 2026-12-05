package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	roledto "grovehub/services/identity/internal/app/dto/role"
	rolemapper "grovehub/services/identity/internal/app/mappers/role"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/role/helpers"
	"grovehub/services/identity/internal/app/services/role/operations/read"
	readhelpers "grovehub/services/identity/internal/app/services/role/operations/read/helpers"
	"grovehub/services/identity/internal/app/services/security/principal"
	rolevalidator "grovehub/services/identity/internal/app/validators/role"
)

type Operation struct {
	repository rolerepo.Repository
	authorizer authorization.Service
	mapper     rolemapper.Mapper
	validator  rolevalidator.Validator
}

var _ read.Operation = (*Operation)(nil)

func New(repository rolerepo.Repository, authorizer authorization.Service, mapper rolemapper.Mapper, validator rolevalidator.Validator) read.Operation {
	return &Operation{repository: repository, authorizer: authorizer, mapper: mapper, validator: validator}
}

func (service *Operation) authorize(ctx context.Context, code authconstants.PermissionCode) (principal.Principal, error) {
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.mapper) || utils.IsNull(service.validator) {
		return principal.Principal{}, authorization.ErrUnavailable
	}
	return helpers.Authorize(ctx, service.authorizer, code)
}

func (service *Operation) Get(ctx context.Context, roleID string) (roledto.Detail, error) {
	actor, err := service.authorize(ctx, authconstants.RoleView)
	if err != nil {
		return roledto.Detail{}, err
	}
	roleID, err = service.validator.NormalizeID(roleID)
	if err != nil {
		return roledto.Detail{}, err
	}
	detail, err := service.repository.FindByID(ctx, actor.TenantID, roleID)
	if err != nil {
		return roledto.Detail{}, err
	}
	return service.mapper.ToDetail(detail), nil
}

func (service *Operation) Search(ctx context.Context, request coresearch.Request) (coresearch.Result[roledto.Detail], error) {
	actor, err := service.authorize(ctx, authconstants.RoleView)
	if err != nil {
		return coresearch.Result[roledto.Detail]{}, err
	}
	query, err := service.validator.NormalizeSearch(request)
	if err != nil {
		return coresearch.Result[roledto.Detail]{}, err
	}
	rows, err := service.repository.Search(ctx, actor.TenantID, query)
	if err != nil {
		return coresearch.Result[roledto.Detail]{}, err
	}
	return readhelpers.Hydrate(query, rows, service.mapper)
}
