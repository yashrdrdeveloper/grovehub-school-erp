package impl

import (
	"context"
	"errors"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"grovehub/services/integration/internal/app/entity"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/repository/connection/constants"
	"time"
)

func (r *ConnectionRepository) SystemMailSender(ctx context.Context, tenantID string) (entity.Connection, error) {
	if err := checkOwner(ctx, tenantID, false); err != nil {
		return entity.Connection{}, err
	}
	var sender entity.Connection
	err := coredatabase.TransactionDB(ctx, r.db).
		Table(constants.SenderTable).
		Joins(constants.SenderJoin).
		Where(constants.ActiveSender, tenantID, domainconstants.Active).
		Take(&sender).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Connection{}, integrationrepository.ErrConnectionNotFound
	}
	return sender, err
}

func (r *ConnectionRepository) ConfigureSystemMailSender(ctx context.Context, tenantID string, connectionID string) error {
	if err := checkOwner(ctx, tenantID, false); err != nil {
		return err
	}
	return coredatabase.RunTransaction(ctx, r.db, func(tx context.Context) error {
		result := coredatabase.TransactionDB(tx, r.db).Exec(
			constants.ConfigureSender,
			tenantID, connectionID, domainconstants.Active,
		)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return integrationrepository.ErrConnectionNotFound
		}
		entry, err := r.Get(tx, tenantID, connectionID)
		if err != nil {
			return err
		}
		return r.recordActivity(tx, entry, "SYSTEM_MAIL_SENDER_CONFIGURED", time.Now().UTC())
	})
}
