package impl

import (
	"context"
	"database/sql"
	"errors"

	"gorm.io/gorm"

	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/receipt"
	"grovehub/services/audit/internal/app/repository/receipt/constants"
)

// @Repository
type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) receipt.Repository {
	return &repository{db: db}
}

func (r *repository) Insert(ctx context.Context, value entity.MutationReceipt) error {
	args := []any{value.ProjectID, value.TenantID, value.ExecutionID, value.WorkloadID,
		value.ResourceType, value.ResourceID, value.Operation, value.PreviousVersion,
		value.CorrelationID, value.OccurredAt}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Exec(constants.Insert, args...)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 1 {
			return nil
		}
		var identical bool
		if err := tx.Raw(constants.Identical, args...).Scan(&identical).Error; err != nil {
			return err
		}
		if !identical {
			return receipt.ErrConflict
		}
		return nil
	})
}

func (r *repository) Get(ctx context.Context, target scope.Target, executionID string) (entity.MutationReceipt, error) {
	var value entity.MutationReceipt
	if target.Level != scope.Tenant || scope.ValidateTarget(target) != nil {
		return value, scope.ErrDenied
	}
	err := r.db.WithContext(ctx).Raw(constants.Get, target.ProjectID, target.TenantID, executionID).Row().Scan(
		&value.ProjectID, &value.TenantID, &value.ExecutionID, &value.WorkloadID,
		&value.ResourceType, &value.ResourceID, &value.Operation, &value.PreviousVersion,
		&value.CorrelationID, &value.OccurredAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return value, gorm.ErrRecordNotFound
	}
	return value, err
}
