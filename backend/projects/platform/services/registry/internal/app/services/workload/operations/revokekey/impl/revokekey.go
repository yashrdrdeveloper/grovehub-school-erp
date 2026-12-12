package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	definitions "grovehub/services/registry/internal/app/constants/error"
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
	if utils.IsNull(operation) {
		return coreerrors.NewError(definitions.Unavailable)
	}
	if err := access.Require(ctx, capability.KeyRevoke); err != nil {
		return err
	}
	if utils.IsNull(operation.validator) {
		return coreerrors.NewError(definitions.Unavailable)
	}
	if _, err := coreannotation.Process(dto.RevokeKeyRequest{Params: dto.KeyParams{WorkloadID: workloadID, KeyID: keyID}}, operation.validator.RevokeKeyRules()); err != nil {
		return err
	}
	if utils.IsNull(operation.repository) {
		return coreerrors.NewError(definitions.Unavailable)
	}
	return helpers.RepositoryError(operation.repository.Revoke(ctx, workloadID, keyID))
}
