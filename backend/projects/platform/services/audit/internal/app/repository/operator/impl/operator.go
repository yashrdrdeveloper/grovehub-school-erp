package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/operator"
	"grovehub/services/audit/internal/app/repository/operator/constants"
)

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) operator.Repository {
	return &repository{db: db}
}

func (r *repository) InsertActivity(ctx context.Context, a entity.OperatorActivity) error {
	args := []any{a.EventID, a.ActorID, a.ResourceID, a.Operation, a.OccurredAt, a.CorrelationID}
	return r.insertImmutable(ctx, constants.InsertActivity, constants.IdenticalActivity, args)
}


func (r *repository) insertImmutable(ctx context.Context, insert, identical string, args []any) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Exec(insert, args...)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 1 {
			return nil
		}

		var same bool
		if err := tx.Raw(identical, args...).Scan(&same).Error; err != nil {
			return err
		}
		if !same {
			return operator.ErrConflict
		}

		return nil
	})
}


func (r *repository) SearchActivities(ctx context.Context, limit, offset int) ([]entity.OperatorActivity, error) {
	records := make([]entity.OperatorActivity, 0)
	rows, err := r.db.WithContext(ctx).Raw(constants.SearchActivities, limit, offset).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var a entity.OperatorActivity
		if err := rows.Scan(&a.EventID, &a.ActorID, &a.ResourceID, &a.Operation, &a.OccurredAt, &a.CorrelationID); err != nil {
			return nil, err
		}
		records = append(records, a)
	}

	return records, rows.Err()
}

