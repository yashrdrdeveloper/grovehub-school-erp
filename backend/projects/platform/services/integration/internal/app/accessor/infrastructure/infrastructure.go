// Package infrastructure defines Integration's durable event-store dependency.
package infrastructure

import (
	"context"

	"grovehub/services/infrastructure/client/messaging"
)

type Event = messaging.Event

type EventStore interface {
	Enqueue(context.Context, Event) error
}

type Publisher interface {
	Publish(context.Context, string, []byte, map[string]string) error
}
