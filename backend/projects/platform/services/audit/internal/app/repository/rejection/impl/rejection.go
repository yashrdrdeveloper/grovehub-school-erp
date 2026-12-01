package impl

import (
	"context"

	"gorm.io/gorm"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/rejection"
	"grovehub/services/audit/internal/app/repository/rejection/constants/query"
	"grovehub/services/audit/internal/app/repository/rejection/helpers"
)

type Repository struct{ db *gorm.DB }

var _ rejection.Storage = (*Repository)(nil)

func New(db *gorm.DB) rejection.Storage {
	return &Repository{db: db}
}

func (repository *Repository) Record(ctx context.Context, eventType string, payload []byte, reason string) error {
	entry := entity.RejectedEvent{
		Fingerprint:  helpers.Fingerprint(eventType, payload, reason),
		EventType:    eventType,
		Reason:       reason,
		PayloadBytes: int64(len(payload)),
	}
	return repository.db.WithContext(ctx).Exec(
		query.Insert, entry.Fingerprint, entry.EventType, entry.Reason, entry.PayloadBytes,
	).Error
}
