package revokegrant

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	capability "grovehub/services/registry/internal/app/constants/authorization"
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
	if err := access.Require(ctx, capability.GrantRevoke); err != nil {
		return err
	}
	if _, err := coreannotation.Process(dto.RevokeGrantRequest{Params: dto.GrantParams{WorkloadID: workloadID, GrantID: grantID}}, operation.validator.RevokeGrantRules()); err != nil {
		return err
	}
	return helpers.RepositoryError(operation.repository.Revoke(ctx, workloadID, grantID))
}
