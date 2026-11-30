package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/projectactivity"
	"grovehub/services/audit/internal/app/repository/projectactivity/constants/query"
)

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) projectactivity.Storage {
	return &repository{db: db}
}

func (r *repository) Insert(ctx context.Context, value entity.ProjectActivity) error {
	if utils.ValidateUUID(value.ProjectID) != nil || utils.ValidateUUID(value.WorkloadID) != nil {
		return scope.ErrDenied
	}
	args := []any{
		value.ProjectID, value.EventID, value.WorkloadID, value.ActorID,
		value.ResourceID, value.Operation, value.OccurredAt, value.CorrelationID,
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Exec(query.Insert, args...)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 1 {
			return nil
		}
		var same bool
		if err := tx.Raw(query.Identical, args...).Scan(&same).Error; err != nil {
			return err
		}
		if !same {
			return projectactivity.ErrConflict
		}
		return nil
	})
}

func (r *repository) Search(ctx context.Context, projectID string, limit, offset int) ([]entity.ProjectActivity, error) {
	if utils.ValidateUUID(projectID) != nil || limit < 1 || limit > 101 || offset < 0 || offset > 999900 {
		return nil, scope.ErrDenied
	}
	rows, err := r.db.WithContext(ctx).Raw(query.Search, projectID, limit, offset).Rows()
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
