package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/workload"
	repository "grovehub/services/registry/internal/app/repository/workloadgrant"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	validator "grovehub/services/registry/internal/app/validators/workload"
)

type RevokeGrantOperation struct {
	repository repository.GrantRepository
	validator  validator.Validator
}

func New(repo repository.GrantRepository, validate validator.Validator) *RevokeGrantOperation {
	return &RevokeGrantOperation{repository: repo, validator: validate}
}
func (operation *RevokeGrantOperation) RevokeGrant(ctx context.Context, workloadID, grantID string) error {
	if utils.IsNull(operation) {
		return coreerrors.NewError(definitions.Unavailable)
	}
	if err := access.Require(ctx, capability.GrantRevoke); err != nil {
		return err
	}
	if utils.IsNull(operation.validator) {
		return coreerrors.NewError(definitions.Unavailable)
	}
	if _, err := coreannotation.Process(dto.RevokeGrantRequest{Params: dto.GrantParams{WorkloadID: workloadID, GrantID: grantID}}, operation.validator.RevokeGrantRules()); err != nil {
		return err
	}
	if utils.IsNull(operation.repository) {
		return coreerrors.NewError(definitions.Unavailable)
	}
	return helpers.RepositoryError(operation.repository.Revoke(ctx, workloadID, grantID))
}
