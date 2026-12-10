package registerkey

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/workloadkey"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	validator "grovehub/services/registry/internal/app/validators/workload"
	"time"
)

type RegisterKeyOperation struct {
	repository repository.KeyRepository
	validator  validator.Validator
}

func New(repo repository.KeyRepository, validate validator.Validator) *RegisterKeyOperation {
	return &RegisterKeyOperation{repository: repo, validator: validate}
}
func (operation *RegisterKeyOperation) RegisterKey(ctx context.Context, workloadID string, input dto.KeyInput) error {
	if err := access.Require(ctx, capability.KeyRegister); err != nil {
		return err
	}
	now := time.Now().UTC()
	if _, err := coreannotation.Process(dto.GetRequest{Params: dto.Params{WorkloadID: workloadID}}, operation.validator.GetRules()); err != nil {
		return err
	}
	input, err := coreannotation.Process(input, operation.validator.KeyRules(now))
	if err != nil {
		return err
	}
	publicKey, err := operation.validator.DecodePublicKey(input)
	if err != nil {
		return err
	}
	return helpers.RepositoryError(operation.repository.Create(ctx, entity.WorkloadKey{KeyID: input.KeyID, WorkloadID: workloadID, PublicKey: publicKey, ValidFrom: input.ValidFrom.UTC(), ValidUntil: input.ValidUntil.UTC(), CreatedAt: now}))
}
