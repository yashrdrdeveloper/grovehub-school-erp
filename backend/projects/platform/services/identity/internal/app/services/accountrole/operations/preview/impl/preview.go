package impl

import (
	"context"
	"slices"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/accountrole/operations/preview"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/accountrole"
)

type Operation struct {
	repository repo.Repository
	authorizer authorization.Service
}

var _ preview.Operation = (*Operation)(nil)

func New(repository repo.Repository, authorizer authorization.Service) preview.Operation {
	return &Operation{repository: repository, authorizer: authorizer}
}

func (service *Operation) Execute(ctx context.Context, accountID string, request dto.Replace) (dto.Preview, error) {
	if utils.IsNull(ctx) {
		return dto.Preview{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return dto.Preview{}, err
	}
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.authorizer) {
		return dto.Preview{}, authorization.ErrUnavailable
	}
	effective, err := service.authorizer.Effective(ctx)
	if err != nil {
		return dto.Preview{}, err
	}
	if !slices.Contains(effective, permission.AccountRoleAssign) {
		return dto.Preview{}, authorization.ErrForbidden
	}
	id, err := validator.NormalizeID(accountID)
	if err != nil {
		return dto.Preview{}, err
	}
	request, err = validator.NormalizeReplace(request)
	if err != nil {
		return dto.Preview{}, err
	}
	current, err := service.repository.Find(ctx, actor.TenantID, id)
	if err != nil {
		return dto.Preview{}, err
	}
	if utils.IsNotEqual(current.Version, request.Version) {
		return dto.Preview{}, repo.ErrVersionConflict
	}
	candidates, err := service.repository.Candidates(ctx, actor.TenantID, preview.RoleIDs(current, request))
	if err != nil {
		return dto.Preview{}, err
	}
	return preview.Evaluate(current, request, candidates, effective)
}
