package impl

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	connectionconstants "grovehub/services/integration/internal/app/constants/connections"
	"grovehub/services/integration/internal/app/entity"
)

func (r *WatchRepository) SaveWatch(ctx context.Context, connectionID, historyID string, expires time.Time) error {
	entry := entity.WebhookSubscription{
		ID:           uuid.NewString(),
		ConnectionID: connectionID,
		Resource:     connectionconstants.GmailMailboxResource,
		ExternalID:   historyID,
		Status:       connectionconstants.Active,
		ExpiresAt:    &expires,
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "connection_id"}, {Name: "resource"}},
		DoUpdates: clause.AssignmentColumns([]string{"external_id", "status", "expires_at"}),
	}).Create(&entry).Error
}
