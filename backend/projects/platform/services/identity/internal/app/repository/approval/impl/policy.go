package impl

import (
	"context"
	"time"

	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approval/constants"
)

func (repository *Repository) Now(ctx context.Context) (time.Time, error) {
	var now time.Time
	err := repository.dbFor(ctx).Raw(constants.Now).Scan(&now).Error
	return now.UTC(), err
}

func (repository *Repository) ActivePolicy(ctx context.Context, tenantID string, requestType kind.RequestType) (approval.Policy, error) {
	var policy approval.Policy
	db := repository.dbFor(ctx)
	result := db.Raw(constants.ActivePolicy, tenantID, requestType).Scan(&policy.PolicyID)
	if result.Error != nil {
		return approval.Policy{}, result.Error
	}
	if result.RowsAffected != 1 {
		return approval.Policy{}, approval.ErrPolicy
	}
	if err := db.Raw(constants.PolicySteps, tenantID, policy.PolicyID).Scan(&policy.Steps).Error; err != nil {
		return approval.Policy{}, err
	}
	return policy, nil
}
