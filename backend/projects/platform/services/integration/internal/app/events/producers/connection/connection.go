// Package connection owns outbound Integration connection events.
package connection

import (
	"context"
	"time"

	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
)

// ChangedProducer publishes a provider notification hint, not a durable outbox
// event. Gmail Pub/Sub retries its request if broker publication fails.
type ChangedProducer interface {
	PublishChanged(ctx context.Context, payload connectiondto.MailboxChanged) error
}

type ActivityProducer interface {
	RecordActivity(context.Context, entity.Connection, string, time.Time) error
}

type Producer interface {
	ChangedProducer
	ActivityProducer
}
