// Package infrastructure defines Foundation's messaging dependency.
package infrastructure

import (
	"context"

	"grovehub/services/infrastructure/client/messaging"
)

type Event = messaging.Event

// EventStore is the transport-neutral event enqueue capability Foundation uses.
type EventStore interface {
	Enqueue(context.Context, Event) error
}
