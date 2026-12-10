package get

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	capability "grovehub/services/registry/internal/app/constants/authorization"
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
	if err := access.Require(ctx, capability.WorkloadRead); err != nil {
		return entity.Workload{}, err
	}
	if _, err := coreannotation.Process(dto.GetRequest{Params: dto.Params{WorkloadID: workloadID}}, operation.validator.GetRules()); err != nil {
		return entity.Workload{}, err
	}
	value, err := operation.repository.Find(ctx, workloadID)
	return value, helpers.RepositoryError(err)
}
