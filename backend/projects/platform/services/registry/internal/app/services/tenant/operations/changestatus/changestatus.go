package changestatus

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/tenant"
	"grovehub/services/registry/internal/app/services/helpers"
	validator "grovehub/services/registry/internal/app/validators/tenant"
)

type ChangeStatusOperation struct {
	repository repository.TenantRepository
	validator  validator.Validator
}

func New(repo repository.TenantRepository, validate validator.Validator) *ChangeStatusOperation {
	return &ChangeStatusOperation{repository: repo, validator: validate}
}

func (operation *ChangeStatusOperation) ChangeStatus(ctx context.Context, projectID, tenantID string, input dto.StatusInput) (entity.Tenant, error) {
	request, err := coreannotation.Process(dto.StatusRequest{Params: dto.Params{ProjectID: projectID, TenantID: tenantID}, RequestBody: input}, operation.validator.StatusRules())
	if err != nil {
		return entity.Tenant{}, err
	}
	input = request.RequestBody
	target := scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID}
	if _, err := scope.Require(ctx, target, capability.TenantStatus); err != nil {
		return entity.Tenant{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	result, err := operation.repository.ChangeStatus(ctx, projectID, tenantID, input.ExpectedVersion, input.Status)
	return result, helpers.RepositoryError(err)
}
