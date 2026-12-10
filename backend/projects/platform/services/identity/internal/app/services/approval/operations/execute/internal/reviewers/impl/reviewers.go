package impl

import (
	"context"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/execute/internal/reviewers"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Validator struct {
	repository repo.Repository
	snapshots  authrepo.Repository
}

var _ reviewers.Validator = (*Validator)(nil)

func New(repository repo.Repository, snapshots authrepo.Repository) reviewers.Validator {
	if utils.IsNull(repository) || utils.IsNull(snapshots) {
		return nil
	}
	return &Validator{repository: repository, snapshots: snapshots}
}

func (validator *Validator) Validate(ctx context.Context, request entity.ApprovalRequest) error {
	if utils.IsNull(ctx) || utils.IsNull(validator) || utils.IsNull(validator.repository) || utils.IsNull(validator.snapshots) {
		return authorization.ErrUnavailable
	}

	records, err := validator.repository.Decisions(ctx, request.TenantID, request.RequestID)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(len(records), request.StepCount) {
		return repo.ErrConflict
	}
	for index, record := range records {
		if utils.IsNotEqual(record.Step, index+1) || utils.IsNotEqual(record.RequesterID, request.RequesterID) || utils.IsEqual(record.ReviewerID, request.RequesterID) || utils.IsNotEqual(record.Decision, kind.Approve) || record.At.Before(request.CreatedAt) || !record.At.Before(request.ExpiresAt) {
			return repo.ErrConflict
		}
		if err := helpers.ReviewerIndependent(request, record.ReviewerID); err != nil {
			return err
		}
		step, err := validator.repository.Step(ctx, request.TenantID, request.RequestID, record.Step)
		if err != nil {
			return err
		}
		if err := validate.Reviewer(ctx, validator.snapshots, principal.Principal{TenantID: request.TenantID, AccountID: record.ReviewerID}, step); err != nil {
			return err
		}
	}
	return nil
}
