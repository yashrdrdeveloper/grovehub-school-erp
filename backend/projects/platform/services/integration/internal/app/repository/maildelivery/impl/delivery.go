package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"

	"gorm.io/gorm"

	"grovehub/services/integration/internal/app/helpers"
	"grovehub/services/integration/internal/app/repository/maildelivery"
	queries "grovehub/services/integration/internal/app/repository/maildelivery/constants/query"
)

// These writes intentionally do not join a caller's transaction. A provider
// dispatch reservation must survive rollback of Identity's delivery update.
type Repository struct {
	db *gorm.DB
}

var _ maildelivery.Repository = (*Repository)(nil)

func New(db *gorm.DB) maildelivery.Repository {
	return &Repository{db: db}
}

func (repository *Repository) Find(ctx context.Context, tenantID string, deliveryID string) (maildelivery.Record, bool, error) {
	var record maildelivery.Record
	if err := helpers.Check(ctx, tenantID, false); err != nil {
		return record, false, err
	}
	result := repository.db.WithContext(ctx).Raw(queries.Find, tenantID, deliveryID).Scan(&record)
	return record, result.RowsAffected == 1, result.Error
}

func (repository *Repository) Reserve(ctx context.Context, tenantID string, deliveryID string, requestHash string) (bool, error) {
	if err := helpers.Check(ctx, tenantID, false); err != nil {
		return false, err
	}
	result := repository.db.WithContext(ctx).Exec(queries.Reserve, tenantID, deliveryID, requestHash)
	return result.RowsAffected == 1, result.Error
}

func (repository *Repository) Accept(ctx context.Context, tenantID string, deliveryID string, requestHash string) error {
	if err := helpers.Check(ctx, tenantID, false); err != nil {
		return err
	}
	result := repository.db.WithContext(ctx).Exec(queries.Accept, tenantID, deliveryID, requestHash)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New(errorconstants.MailDispatchReservationMissingMessage)
	}
	return nil
}
