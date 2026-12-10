package validate

import (
	"context"
	"slices"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	assignmentrepo "grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	accountrolehelpers "grovehub/services/identity/internal/app/services/accountrole/helpers"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/authorization"
)

func Assignment(ctx context.Context, assignments assignmentrepo.Repository, authorizer authorization.Service, tenantID string, intent dto.AssignmentIntent) error {
	if utils.IsNull(ctx) || utils.IsNull(assignments) || utils.IsNull(authorizer) {
		return authorization.ErrUnavailable
	}

	current, err := assignments.Find(ctx, tenantID, intent.AccountID)
	if err != nil {
		return err
	}
	request := helpers.AssignmentReplacement(intent)
	candidates, err := assignments.Candidates(ctx, tenantID, accountrolehelpers.RoleIDs(current, accountrolehelpers.ToRepositoryReplacement(request)))
	if err != nil {
		return err
	}
	effective, err := authorizer.Effective(ctx)
	if err != nil {
		return err
	}
	result, err := accountrolehelpers.Evaluate(current, request, candidates, effective)
	if err != nil {
		return err
	}
	if !slices.Equal(result.RoleVersions, intent.RoleVersions) {
		return assignmentrepo.ErrVersionConflict
	}
	if !result.ApprovalRequired {
		return repo.ErrInvalid
	}
	return nil
}
