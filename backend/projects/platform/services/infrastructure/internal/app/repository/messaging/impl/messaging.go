package impl

import (
	"context"
	"errors"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	messagingconstants "grovehub/services/infrastructure/internal/app/constants/domain"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	"grovehub/services/infrastructure/internal/app/entity"
	repository "grovehub/services/infrastructure/internal/app/repository/messaging"
	query "grovehub/services/infrastructure/internal/app/repository/messaging/constants/query"
)

type messagingRepository struct {
	db *gorm.DB
}

var _ repository.Repository = (*messagingRepository)(nil)

func New(db *gorm.DB) repository.Repository {
	return &messagingRepository{db: db}
}

// Enqueue participates in the caller's GORM transaction (same PostgreSQL DB).
func (store *messagingRepository) Enqueue(ctx context.Context, entry entity.Messaging) error {
	if store.db == nil {
		return errorcode.ErrInvalidStore
	}
	if entry.EventID == "" || entry.Topic == "" || len(entry.Payload) == 0 || len(entry.Metadata) == 0 {
		return errorcode.ErrInvalidMessage
	}
	return coredatabase.TransactionDB(ctx, store.db).Table(entry.TableName()).Create(&entry).Error
}

func (store *messagingRepository) Published(ctx context.Context, projectID, tenantID, eventID string) (entity.Messaging, error) {
	if store.db == nil {
		return entity.Messaging{}, errorcode.ErrInvalidStore
	}
	var entry entity.Messaging
	err := store.db.WithContext(ctx).Select(query.ReplaySentEventProjection).
		Where(query.ReplaySentEventCondition, eventID, messagingconstants.MessagingSent, projectID, tenantID).Take(&entry).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Messaging{}, repository.ErrNotFound
	}
	return entry, err
}
