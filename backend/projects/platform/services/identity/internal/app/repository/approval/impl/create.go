package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	producerimpl "grovehub/services/identity/internal/app/events/producers/approval/impl"
	"grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approval/constants"
)

func (repository *Repository) Insert(ctx context.Context, request entity.ApprovalRequest, steps []approval.Step) error {
	if !repository.available(ctx) || utils.IsNull(repository.recorder) || !coredatabase.TransactionActive(ctx) {
		return producerimpl.ErrUnavailable
	}
	if utils.IsEmpty(request.TenantID) || utils.IsEmpty(request.RequestID) || utils.IsNotEqual(len(steps), request.StepCount) {
		return approval.ErrInvalid
	}
	db := repository.dbFor(ctx)
	if err := db.Exec(constants.InsertRequest, request.RequestID, request.TenantID, request.PolicyID, request.RequesterID, request.RequestType, string(request.Payload), request.PayloadSHA256, request.Reason, request.IdempotencyKey, request.Status, request.CurrentStep, request.StepCount, request.Version, request.ExpiresAt, request.CreatedAt, request.UpdatedAt).Error; err != nil {
		return err
	}
	for _, step := range steps {
		if err := db.Exec(constants.InsertStep, request.TenantID, request.RequestID, step.Number, step.Permission, step.RoleID).Error; err != nil {
			return err
		}
	}
	return repository.recorder.Record(ctx, eventconstants.Created, nil, request)
}
