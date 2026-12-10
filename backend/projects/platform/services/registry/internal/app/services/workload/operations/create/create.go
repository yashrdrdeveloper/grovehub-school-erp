package create

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/id"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/workload"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	validator "grovehub/services/registry/internal/app/validators/workload"
	"time"
)

type CreateOperation struct {
	repository repository.WorkloadRepository
	validator  validator.Validator
}

func New(repo repository.WorkloadRepository, validate validator.Validator) *CreateOperation {
	return &CreateOperation{repository: repo, validator: validate}
}
func (operation *CreateOperation) Create(ctx context.Context, input dto.CreateInput) (entity.Workload, error) {
	if err := access.Require(ctx, capability.WorkloadCreate); err != nil {
		return entity.Workload{}, err
	}
	request, err := coreannotation.Process(dto.CreateRequest{RequestBody: input}, operation.validator.CreateRules())
	if err != nil {
		return entity.Workload{}, err
	}
	input = request.RequestBody
	gid, err := id.NewUUIDv7()
	if err != nil {
		return entity.Workload{}, helpers.RepositoryError(err)
	}
	now := time.Now().UTC()
	value, err := operation.repository.Create(ctx, entity.Workload{WorkloadID: gid, ProjectID: input.ProjectID, Issuer: input.Issuer, Subject: input.Subject, Status: status.Disabled, Version: status.InitialVersion, CreatedAt: now, UpdatedAt: now})
	return value, helpers.RepositoryError(err)
}
