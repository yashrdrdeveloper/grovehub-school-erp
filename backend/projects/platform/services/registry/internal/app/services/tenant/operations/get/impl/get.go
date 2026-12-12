package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/tenant"
	"grovehub/services/registry/internal/app/services/helpers"
	validator "grovehub/services/registry/internal/app/validators/tenant"
)

type GetOperation struct {
	repository repository.TenantRepository
	validator  validator.Validator
}

func New(repo repository.TenantRepository, validate validator.Validator) *GetOperation {
	return &GetOperation{repository: repo, validator: validate}
}

func (operation *GetOperation) Get(ctx context.Context, projectID, tenantID string) (entity.Tenant, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.validator) {
		return entity.Tenant{}, coreerrors.NewError(definitions.Unavailable)
	}
	request := dto.GetRequest{Params: dto.Params{ProjectID: projectID, TenantID: tenantID}}
	if _, err := coreannotation.Process(request, operation.validator.GetRules()); err != nil {
		return entity.Tenant{}, err
	}
	target := scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID}
	if _, err := scope.Require(ctx, target, capability.TenantRead); err != nil {
		return entity.Tenant{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	if utils.IsNull(operation.repository) {
		return entity.Tenant{}, coreerrors.NewError(definitions.Unavailable)
	}
	result, err := operation.repository.Find(ctx, projectID, tenantID)
	return result, helpers.RepositoryError(err)
}
