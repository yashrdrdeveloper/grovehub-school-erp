package revokekey

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	dto "grovehub/services/registry/internal/app/dto/workload"
	repository "grovehub/services/registry/internal/app/repository/workloadkey"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	validator "grovehub/services/registry/internal/app/validators/workload"
)

type RevokeKeyOperation struct {
	repository repository.KeyRepository
	validator  validator.Validator
}

func New(repo repository.KeyRepository, validate validator.Validator) *RevokeKeyOperation {
	return &RevokeKeyOperation{repository: repo, validator: validate}
}
func (operation *RevokeKeyOperation) RevokeKey(ctx context.Context, workloadID, keyID string) error {
	if err := access.Require(ctx, capability.KeyRevoke); err != nil {
		return err
	}
	if _, err := coreannotation.Process(dto.RevokeKeyRequest{Params: dto.KeyParams{WorkloadID: workloadID, KeyID: keyID}}, operation.validator.RevokeKeyRules()); err != nil {
		return err
	}
	return helpers.RepositoryError(operation.repository.Revoke(ctx, workloadID, keyID))
}
