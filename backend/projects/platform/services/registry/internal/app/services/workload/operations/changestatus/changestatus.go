package changestatus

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

type ChangeStatusOperation struct {
	repository repository.WorkloadRepository
	validator  validator.Validator
}

func New(repo repository.WorkloadRepository, validate validator.Validator) *ChangeStatusOperation {
	return &ChangeStatusOperation{repository: repo, validator: validate}
}
func (operation *ChangeStatusOperation) ChangeStatus(ctx context.Context, workloadID string, input dto.StatusInput) (entity.Workload, error) {
	if err := access.Require(ctx, capability.WorkloadStatus); err != nil {
		return entity.Workload{}, err
	}
	request, err := coreannotation.Process(dto.StatusRequest{Params: dto.Params{WorkloadID: workloadID}, RequestBody: input}, operation.validator.StatusRules())
	if err != nil {
		return entity.Workload{}, err
	}
	input = request.RequestBody
	value, err := operation.repository.ChangeStatus(ctx, workloadID, input.ExpectedVersion, input.Status)
	return value, helpers.RepositoryError(err)
}
