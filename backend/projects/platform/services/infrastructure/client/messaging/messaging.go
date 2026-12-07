// Package messaging exposes Infrastructure's transport-neutral broker client
// and transactional event-store contracts.
package messaging

import (
	"context"

	coreevents "grovehub/libs/core/events"
	"grovehub/services/infrastructure/client/messaging/constants"
	"grovehub/services/infrastructure/internal/app/client/messaging/helpers"
	config "grovehub/services/infrastructure/internal/app/config/messaging"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
)

type (
	Config         = config.Messaging
	Event          = coreevents.Event
	Message        = dto.Message
	Handler        = dto.Handler
	MessageHandler = dto.MessageHandler
	ReplaySource   = coreevents.ReplaySource
	PublishOptions = dto.PublishOptions
)

const ProviderNATS = config.ProviderNATS

var ErrReplayUnavailable = constants.ErrReplayUnavailable

// @Client messagingClient
type Client interface {
	// @Proxy service.Publish
	Publish(ctx context.Context, topic string, payload []byte, metadata map[string]string) error

	// @Proxy service.PublishWithOptions
	PublishWithOptions(ctx context.Context, topic string, payload []byte, metadata map[string]string, options PublishOptions) error

	// @Proxy service.Consume
	Consume(ctx context.Context, topic string, handler Handler) error

	// @Proxy service.Health
	Health(ctx context.Context) error
}

// MessagingClient preserves the existing public type name.
type MessagingClient = Client

type EventStore interface {
	Enqueue(ctx context.Context, event Event) error
}

// BindEventSource binds an event store to a source chosen at service composition.
// The Infrastructure repository derives reserved provenance from this adapter.
func BindEventSource(store EventStore, source string) EventStore {
	return helpers.BindSource(store, source)
}

const ProducerSourceMetadata = constants.ProducerSource

const EventIDMetadata = constants.EventID

const (
	ProjectIDMetadata  = constants.ProjectID
	TenantIDMetadata   = constants.TenantID
	ScopeLevelMetadata = constants.ScopeLevel
)

type Publisher interface {
	Publish(ctx context.Context, topic string, payload []byte, metadata map[string]string) error
}

func DefaultMessaging() Config {
	return config.FromEnv()
}

func FromEnv() Config {
	return config.FromEnv()
}

// WithConsumerGroup selects an independent logical subscriber.
func WithConsumerGroup(ctx context.Context, group string) context.Context {
	return helpers.WithConsumerGroup(ctx, group)
}

func ConsumerGroup(ctx context.Context) string {
	return helpers.ConsumerGroup(ctx)
}

// WithSubscriptionObserver reports subscription readiness and termination.
// The observer must be safe for concurrent use.
func WithSubscriptionObserver(ctx context.Context, observer func(bool)) context.Context {
	return helpers.WithSubscriptionObserver(ctx, observer)
}

func NotifySubscription(ctx context.Context, ready bool) {
	helpers.NotifySubscription(ctx, ready)
}
