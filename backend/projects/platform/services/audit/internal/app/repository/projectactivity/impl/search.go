package impl

import (
	"context"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/constants/pagination"
	"grovehub/services/audit/internal/app/entity"
	queries "grovehub/services/audit/internal/app/repository/projectactivity/constants/query"
)

func (repository *Repository) Search(ctx context.Context, projectID string, limit, offset int) ([]entity.ProjectActivity, error) {
	if utils.ValidateUUID(projectID) != nil || limit < 1 || limit > pagination.MaxLookaheadSize || offset < 0 || offset > pagination.MaxOffset {
		return nil, scope.ErrDenied
	}
	rows, err := repository.db.WithContext(ctx).Raw(queries.Search, projectID, limit, offset).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	values := make([]entity.ProjectActivity, 0, limit)
	for rows.Next() {
		var value entity.ProjectActivity
		if err := rows.Scan(
			&value.ProjectID, &value.EventID, &value.WorkloadID, &value.ActorID,
			&value.ResourceID, &value.Operation, &value.OccurredAt, &value.CorrelationID,
		); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}
