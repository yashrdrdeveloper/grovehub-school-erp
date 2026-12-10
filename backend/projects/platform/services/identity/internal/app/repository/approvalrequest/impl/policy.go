package impl

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	approvalhelpers "grovehub/services/identity/internal/app/helpers/approval"
	"grovehub/services/identity/internal/app/repository/approvalrequest"
	queries "grovehub/services/identity/internal/app/repository/approvalrequest/constants/query"
)

func (repository *Repository) Now(ctx context.Context) (time.Time, error) {
	if !repository.available(ctx) {
		return time.Time{}, approval.ErrInvalid
	}

	var now time.Time
	err := repository.dbFor(ctx).Raw(queries.Now).Scan(&now).Error
	return now.UTC(), err
}

func (repository *Repository) ActivePolicy(ctx context.Context, tenantID string, requestType kind.RequestType) (approval.Policy, error) {
	if !repository.available(ctx) || utils.IsEmpty(tenantID) || !approvalhelpers.IsKnownRequestType(requestType) {
		return approval.Policy{}, approval.ErrInvalid
	}

	var policy approval.Policy
	db := repository.dbFor(ctx)
	result := db.Raw(queries.ActivePolicy, tenantID, requestType).Scan(&policy.PolicyID)
	if result.Error != nil {
		return approval.Policy{}, result.Error
	}
	if result.RowsAffected != 1 {
		return approval.Policy{}, approval.ErrPolicy
	}
	if err := db.Raw(queries.PolicySteps, tenantID, policy.PolicyID).Scan(&policy.Steps).Error; err != nil {
		return approval.Policy{}, err
	}
	return policy, nil
}
