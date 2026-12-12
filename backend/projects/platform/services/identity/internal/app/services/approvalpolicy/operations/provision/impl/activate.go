package impl

import (
	"context"
	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	policyrepo "grovehub/services/identity/internal/app/repository/approvalpolicy"
	policysteprepo "grovehub/services/identity/internal/app/repository/approvalpolicystep"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	constants "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/constants"
	"grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/helpers"
)

func activate(ctx context.Context, manifest approvalpolicy.Manifest, revision approvalpolicy.Revision, policies policyrepo.Repository, steps policysteprepo.Repository, reviewers rolepermissionrepo.ReviewerEligibilityReader) (approvalpolicy.Activated, error) {
	version, err := policies.CurrentVersion(ctx, manifest.TenantID, revision.Type)
	if err != nil {
		return approvalpolicy.Activated{}, err
	}
	if utils.IsNotEqual(version, revision.ExpectedVersion) {
		return approvalpolicy.Activated{}, approvalpolicy.ErrConflict
	}
	for _, step := range revision.Steps {
		known, sufficient, err := helpers.ReviewerEligibility(reviewers, ctx, manifest.TenantID, step.Permission, step.RoleID)
		if err != nil {
			return approvalpolicy.Activated{}, err
		}
		if !known {
			return approvalpolicy.Activated{}, approvalpolicy.ErrInvalid
		}
		// Two accounts allow requester exclusion. Assignment requests can
		// still exclude a second beneficiary; this is not a liveness guarantee.
		if !sufficient {
			return approvalpolicy.Activated{}, approvalpolicy.ErrReviewers
		}
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return approvalpolicy.Activated{}, err
	}
	if err := policies.Deactivate(ctx, manifest.TenantID, revision.Type); err != nil {
		return approvalpolicy.Activated{}, err
	}
	next := approvalpolicy.Activated{Type: revision.Type, PolicyID: id.String(), Version: version + 1}
	if err := policies.Create(ctx, entity.ApprovalPolicy{PolicyID: next.PolicyID, TenantID: manifest.TenantID, RequestType: next.Type, Version: next.Version, Active: true, CreatedBy: manifest.AuthorID}); err != nil {
		return approvalpolicy.Activated{}, err
	}
	for index, step := range revision.Steps {
		if err := steps.Create(ctx, entity.ApprovalPolicyStep{TenantID: manifest.TenantID, PolicyID: next.PolicyID, StepNumber: index + constants.InitialPolicyStepOrdinal, RequiredPermissionCode: string(step.Permission), RequiredRoleID: step.RoleID}); err != nil {
			return approvalpolicy.Activated{}, err
		}
	}
	return next, nil
}
