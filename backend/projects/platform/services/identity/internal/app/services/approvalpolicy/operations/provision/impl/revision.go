package impl

import (
	"context"
	"errors"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	approvalpolicyrepo "grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/approvalpolicystep"
	approvalrequest "grovehub/services/identity/internal/app/repository/approvalrequest"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/helpers"
	policyvalidation "grovehub/services/identity/internal/app/validators/approval/helpers"
)

func requireRevision(ctx context.Context, tenantID string, revision approvalpolicy.Activated, policies approvalpolicyrepo.Repository, steps approvalpolicystep.Repository, reviewers rolepermissionrepo.ReviewerEligibilityReader) error {
	active, err := policies.FindActive(ctx, tenantID, revision.Type)
	if err != nil {
		if errors.Is(err, approvalpolicyrepo.ErrNotFound) {
			return approvalpolicy.ErrNotReady
		}
		return err
	}
	if utils.IsNotEqual(active.PolicyID, revision.PolicyID) || utils.IsNotEqual(active.Version, revision.Version) {
		return approvalpolicy.ErrNotReady
	}
	rows, err := steps.ListByPolicy(ctx, tenantID, active.PolicyID)
	if err != nil {
		return err
	}
	policy := approvalrequest.Policy{PolicyID: active.PolicyID, Steps: make([]approvalrequest.Step, 0, len(rows))}
	for _, row := range rows {
		policy.Steps = append(policy.Steps, approvalrequest.Step{
			Number: row.StepNumber, Permission: authconstants.PermissionCode(row.RequiredPermissionCode), RoleID: row.RequiredRoleID,
		})
	}
	if err := policyvalidation.ValidatePolicy(policy); err != nil {
		return approvalpolicy.ErrNotReady
	}
	for _, step := range policy.Steps {
		known, sufficient, err := helpers.ReviewerEligibility(reviewers, ctx, tenantID, step.Permission, step.RoleID)
		if err != nil {
			return err
		}
		if !known || !sufficient {
			return approvalpolicy.ErrNotReady
		}
	}
	return nil
}
