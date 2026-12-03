package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approval/constants"
)

func (reader *Reader) Get(ctx context.Context, visibility approval.Visibility, requestID string) (entity.ApprovalRequest, error) {
	if utils.IsEmpty(requestID) {
		return entity.ApprovalRequest{}, approval.ErrInvalid
	}

	db, err := reader.scoped(ctx, visibility)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	var request entity.ApprovalRequest
	result := db.Select(constants.RequestProjection).Where(constants.RequestPredicate, requestID).Scan(&request)
	if result.Error != nil {
		return entity.ApprovalRequest{}, result.Error
	}
	if result.RowsAffected != 1 || utils.IsNotEqual(request.TenantID, visibility.TenantID) || utils.IsNotEqual(request.RequestID, requestID) {
		return entity.ApprovalRequest{}, approval.ErrNotFound
	}
	return request, nil
}
