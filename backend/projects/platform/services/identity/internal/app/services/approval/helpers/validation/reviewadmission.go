package validate

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// ReviewAdmission verifies independence, the current review step, and stored intent integrity.
// The caller owns the locked approval transaction.
func ReviewAdmission(ctx context.Context, repository repo.Repository, snapshots authrepo.Repository, actor principal.Principal, current entity.ApprovalRequest) error {
	if err := helpers.ReviewerIndependent(current, actor.AccountID); err != nil {
		return err
	}
	step, err := repository.Step(ctx, actor.TenantID, current.RequestID, current.CurrentStep)
	if err != nil {
		return err
	}
	if err := Reviewer(ctx, snapshots, actor, step); err != nil {
		return err
	}
	_, validationErr := helpers.NormalizeIntent(current)
	return validationErr
}
