// Package infrastructure defines Audit's messaging and replay boundary.
package infrastructure

import (
	"context"

	messaging "grovehub/services/infrastructure/client/messaging"
)

type (
	Event           = messaging.Event
	Message         = messaging.Message
	EventStore      = messaging.EventStore
	MessagingClient = messaging.MessagingClient
	ReplaySource    = messaging.ReplaySource
)

const ProducerSourceMetadata = messaging.ProducerSourceMetadata

var ErrReplayUnavailable = messaging.ErrReplayUnavailable

func BindEventSource(store EventStore, source string) EventStore {
	return messaging.BindEventSource(store, source)
}

func WithConsumerGroup(ctx context.Context, group string) context.Context {
	return messaging.WithConsumerGroup(ctx, group)
}

func WithSubscriptionObserver(ctx context.Context, observer func(bool)) context.Context {
	return messaging.WithSubscriptionObserver(ctx, observer)
}
