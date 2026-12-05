// Package infrastructure defines Identity's durable event-store dependency.
package infrastructure

import (
	"context"

	"grovehub/services/infrastructure/client/messaging"
)

type Event = messaging.Event

type EventStore interface {
	Enqueue(context.Context, Event) error
}
