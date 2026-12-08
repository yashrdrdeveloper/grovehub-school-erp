package impl

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"
	coredatabase "grovehub/libs/core/database"
	providerconstants "grovehub/services/integration/internal/app/constants/provider"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/repository/ownership"
	queryconstants "grovehub/services/integration/internal/app/repository/watch/constants"

	connectionconstants "grovehub/services/integration/internal/app/constants/domain"
	"grovehub/services/integration/internal/app/entity"
)

func (r *WatchRepository) SaveWatch(ctx context.Context, connectionID, historyID string, expires time.Time) error {
	if ctx == nil || ctx.Err() != nil {
		return integrationrepository.ErrConnectionNotFound
	}
	return coredatabase.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, r.db)
		var connection entity.Connection
		err := db.Clauses(clause.Locking{Strength: queryconstants.LockUpdate}).
			Where(queryconstants.ActiveGmailConnection, connectionID, providerconstants.Gmail, connectionconstants.Active).
			Take(&connection).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return integrationrepository.ErrConnectionNotFound
		}
		if err != nil {
			return err
		}
		if err := ownership.Check(tx, connection.TenantID, false); err != nil {
			return integrationrepository.ErrConnectionNotFound
		}

		entry := entity.WebhookSubscription{
			ID:           uuid.NewString(),
			ConnectionID: connectionID,
			Resource:     connectionconstants.GmailMailboxResource,
			ExternalID:   historyID,
			Status:       connectionconstants.Active,
			ExpiresAt:    &expires,
		}
		return db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "connection_id"}, {Name: "resource"}},
			DoUpdates: clause.AssignmentColumns([]string{"external_id", "status", "expires_at"}),
		}).Create(&entry).Error
	})
}
