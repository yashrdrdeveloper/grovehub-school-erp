package creategrant

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/workloadgrant"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	validator "grovehub/services/registry/internal/app/validators/workload"
	"time"
)

type CreateGrantOperation struct {
	repository repository.GrantRepository
	validator  validator.Validator
}

func New(repo repository.GrantRepository, validate validator.Validator) *CreateGrantOperation {
	return &CreateGrantOperation{repository: repo, validator: validate}
}
func (operation *CreateGrantOperation) CreateGrant(ctx context.Context, workloadID string, input dto.GrantInput) (string, error) {
	if err := access.Require(ctx, capability.GrantCreate); err != nil {
		return "", err
	}
	request, err := coreannotation.Process(dto.GrantRequest{Params: dto.Params{WorkloadID: workloadID}, RequestBody: input}, operation.validator.GrantRules())
	if err != nil {
		return "", err
	}
	input = request.RequestBody
	gid, err := id.NewUUIDv7()
	if err != nil {
		return "", helpers.RepositoryError(err)
	}
	err = operation.repository.Create(ctx, entity.WorkloadGrant{GrantID: gid, WorkloadID: workloadID, TargetProjectID: utils.OptionalString(input.TargetProjectID), TargetTenantID: utils.OptionalString(input.TargetTenantID), Scope: input.Scope, Capability: input.Capability, AllowDelegation: input.AllowDelegation, CreatedAt: time.Now().UTC()})
	if err != nil {
		return "", helpers.RepositoryError(err)
	}
	return gid, nil
}
