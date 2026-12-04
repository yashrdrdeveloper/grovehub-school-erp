package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	producerimpl "grovehub/services/identity/internal/app/events/producers/approval/impl"
	"grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approval/constants"
)

func (repository *Repository) InsertDecision(ctx context.Context, tenantID string, requestID string, record approval.ReviewRecord) error {
	if !repository.available(ctx) || utils.IsNull(repository.recorder) || !coredatabase.TransactionActive(ctx) {
		return producerimpl.ErrUnavailable
	}
	return repository.dbFor(ctx).Exec(constants.InsertDecision, tenantID, requestID, record.RequesterID, record.Step, record.ReviewerID, record.Decision, record.Comment, record.At).Error
}

func (repository *Repository) Advance(ctx context.Context, before entity.ApprovalRequest, next entity.ApprovalRequest) error {
	if !repository.available(ctx) || utils.IsNull(repository.recorder) || !coredatabase.TransactionActive(ctx) {
		return producerimpl.ErrUnavailable
	}
	if utils.IsNotEqual(before.TenantID, next.TenantID) || utils.IsNotEqual(before.RequestID, next.RequestID) || next.Version != before.Version+1 {
		return approval.ErrInvalid
	}
	operation := string(next.Status)
	if utils.IsEqual(before.Status, kind.Pending) && (utils.IsEqual(next.Status, kind.Pending) || utils.IsEqual(next.Status, kind.Approved)) {
		operation = string(kind.Approve)
	} else if utils.IsEqual(next.Status, kind.Rejected) {
		operation = string(kind.Reject)
	}
	result := repository.dbFor(ctx).Exec(constants.Advance, next.Status, next.CurrentStep, next.Version, next.UpdatedAt, before.TenantID, before.RequestID, before.Version, before.Status, before.CurrentStep)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return approval.ErrConflict
	}
	return repository.recorder.Record(ctx, operation, &before, next)
}
