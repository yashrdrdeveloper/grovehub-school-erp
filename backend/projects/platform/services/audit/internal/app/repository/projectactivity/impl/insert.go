package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/helpers"
	"grovehub/services/audit/internal/app/repository/projectactivity"
	queries "grovehub/services/audit/internal/app/repository/projectactivity/constants/query"
)

func (repository *Repository) Insert(ctx context.Context, value entity.ProjectActivity) error {
	if utils.ValidateUUID(value.ProjectID) != nil || utils.ValidateUUID(value.WorkloadID) != nil {
		return scope.ErrDenied
	}
	return helpers.InsertImmutable(ctx, repository.db, queries.Insert, queries.Identical, projectactivity.ErrConflict,
		value.ProjectID, value.EventID, value.WorkloadID, value.ActorID,
		value.ResourceID, value.Operation, value.OccurredAt, value.CorrelationID,
	)
}
