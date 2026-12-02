package impl

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approval/constants"
)

func (reader *Reader) Get(ctx context.Context, visibility approval.Visibility, requestID string) (entity.ApprovalRequest, error) {
	db, err := reader.scoped(ctx, visibility)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	var request entity.ApprovalRequest
	result := db.Select(constants.RequestProjection).Where(constants.RequestPredicate, requestID).Scan(&request)
	if result.Error != nil {
		return entity.ApprovalRequest{}, result.Error
	}
	if result.RowsAffected != 1 {
		return entity.ApprovalRequest{}, approval.ErrNotFound
	}
	return request, nil
}
