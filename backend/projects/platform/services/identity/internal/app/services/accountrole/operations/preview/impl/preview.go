package impl

import (
	"context"
	"slices"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
	repohelpers "grovehub/services/identity/internal/app/repository/accountrole/helpers"
	accountrolehelpers "grovehub/services/identity/internal/app/services/accountrole/helpers"
	"grovehub/services/identity/internal/app/services/accountrole/operations/preview"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/accountrole"
)

type Operation struct {
	repository repo.Repository
	authorizer authorization.Service
	validator  validator.Validator
}

var _ preview.Operation = (*Operation)(nil)

func New(repository repo.Repository, authorizer authorization.Service, validation validator.Validator) preview.Operation {
	return &Operation{repository: repository, authorizer: authorizer, validator: validation}
}

func (service *Operation) Execute(ctx context.Context, accountID string, request dto.Replace) (dto.Preview, error) {
	if utils.IsNull(ctx) {
		return dto.Preview{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return dto.Preview{}, err
	}
	if utils.IsNull(service) || utils.IsNull(service.repository) || utils.IsNull(service.authorizer) || utils.IsNull(service.validator) {
		return dto.Preview{}, authorization.ErrUnavailable
	}
	effective, err := service.authorizer.Effective(ctx)
	if err != nil {
		return dto.Preview{}, err
	}
	if !slices.Contains(effective, authconstants.AccountRoleAssign) {
		return dto.Preview{}, authorization.ErrForbidden
	}
	validated, err := coreannotation.Process(dto.PreviewRequest{Params: dto.ByID{AccountID: accountID}, RequestBody: request}, service.validator.PreviewRules())
	if err != nil {
		return dto.Preview{}, err
	}
	id, request := validated.Params.AccountID, validated.RequestBody
	current, err := service.repository.Find(ctx, actor.TenantID, id)
	if err != nil {
		return dto.Preview{}, err
	}
	if utils.IsNotEqual(current.Version, request.Version) {
		return dto.Preview{}, repo.ErrVersionConflict
	}
	candidates, err := service.repository.Candidates(ctx, actor.TenantID, repohelpers.RoleIDs(current, accountrolehelpers.ToRepositoryReplacement(request)))
	if err != nil {
		return dto.Preview{}, err
	}
	return accountrolehelpers.Evaluate(current, request, candidates, effective)
}
