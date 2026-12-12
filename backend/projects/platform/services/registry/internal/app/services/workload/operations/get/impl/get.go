package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/workload"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	validator "grovehub/services/registry/internal/app/validators/workload"
)

type GetOperation struct {
	repository repository.WorkloadRepository
	validator  validator.Validator
}

func New(repo repository.WorkloadRepository, validate validator.Validator) *GetOperation {
	return &GetOperation{repository: repo, validator: validate}
}
func (operation *GetOperation) Get(ctx context.Context, workloadID string) (entity.Workload, error) {
	if utils.IsNull(operation) {
		return entity.Workload{}, coreerrors.NewError(definitions.Unavailable)
	}
	if err := access.Require(ctx, capability.WorkloadRead); err != nil {
		return entity.Workload{}, err
	}
	if utils.IsNull(operation.validator) {
		return entity.Workload{}, coreerrors.NewError(definitions.Unavailable)
	}
	if _, err := coreannotation.Process(dto.GetRequest{Params: dto.Params{WorkloadID: workloadID}}, operation.validator.GetRules()); err != nil {
		return entity.Workload{}, err
	}
	if utils.IsNull(operation.repository) {
		return entity.Workload{}, coreerrors.NewError(definitions.Unavailable)
	}
	value, err := operation.repository.Find(ctx, workloadID)
	return value, helpers.RepositoryError(err)
}
