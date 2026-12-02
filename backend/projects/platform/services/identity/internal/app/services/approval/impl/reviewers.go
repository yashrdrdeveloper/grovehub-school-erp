package impl

import (
	"context"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (executor *Executor) reviewers(ctx context.Context, request entity.ApprovalRequest) error {
	records, err := executor.service.repository.Decisions(ctx, request.TenantID, request.RequestID)
	if err != nil {
		return err
	}
	if len(records) != request.StepCount {
		return repo.ErrConflict
	}
	for index, record := range records {
		if record.Step != index+1 || utils.IsNotEqual(record.RequesterID, request.RequesterID) || utils.IsEqual(record.ReviewerID, request.RequesterID) || record.Decision != kind.Approve || record.At.Before(request.CreatedAt) || !record.At.Before(request.ExpiresAt) {
			return repo.ErrConflict
		}
		if err := helpers.ReviewerIndependent(request, record.ReviewerID); err != nil {
			return err
		}
		step, err := executor.service.repository.Step(ctx, request.TenantID, request.RequestID, record.Step)
		if err != nil {
			return err
		}
		if err := validate.Reviewer(ctx, executor.service.snapshots, principal.Principal{TenantID: request.TenantID, AccountID: record.ReviewerID}, step); err != nil {
			return err
		}
	}
	return nil
}
