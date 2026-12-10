package impl

import (
	"context"

	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/rejectedevent/constants/query"
	"grovehub/services/audit/internal/app/repository/rejectedevent/helpers"
)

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
