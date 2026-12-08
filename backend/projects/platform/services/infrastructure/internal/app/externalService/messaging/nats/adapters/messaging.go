package adapters

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	inframessaging "grovehub/services/infrastructure/client/messaging"
	"grovehub/services/infrastructure/client/messaging/constants"
	errorconstants "grovehub/services/infrastructure/internal/app/constants/error"
	"regexp"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	watermillnats "github.com/ThreeDotsLabs/watermill-nats/v2/pkg/nats"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	infrastructureconfig "grovehub/services/infrastructure/internal/app/config/messaging"
	messagingdto "grovehub/services/infrastructure/internal/app/dto/messaging"
	natscontract "grovehub/services/infrastructure/internal/app/externalService/messaging/nats"
	natsconstants "grovehub/services/infrastructure/internal/app/externalService/messaging/nats/constants"
	messagingstrategies "grovehub/services/infrastructure/internal/app/services/messaging/strategies"
)

// The vendor adapter is verified against the annotated external service contract.
// Business services depend on MessagingClient, never on NATS directly.

const traceIDMetadataKey = "X-Trace-ID"

var consumerGroupPattern = regexp.MustCompile(natsconstants.ConsumerGroupPattern)

var _ natscontract.Service = (*Adapter)(nil)
var _ messagingstrategies.Strategy = (*Adapter)(nil)

type Adapter struct {
	url              string
	publisher        message.Publisher
	subscriber       message.Subscriber
	subscriberConfig watermillnats.SubscriberConfig
}

func New(config infrastructureconfig.Messaging) (*Adapter, error) {
	jetStream := watermillnats.JetStreamConfig{
		AutoProvision: true,
		TrackMsgID:    true,
		AckAsync:      false,
		DurablePrefix: config.DurablePrefix,
	}

	publisher, err := watermillnats.NewPublisher(
		watermillnats.PublisherConfig{
			URL:       config.NATSURL,
			JetStream: jetStream,
		},
		watermill.NopLogger{},
	)
	if err != nil {
		return nil, err
	}

	subscriberConfig := watermillnats.SubscriberConfig{
		URL:              config.NATSURL,
		QueueGroupPrefix: config.QueueGroupPrefix,
		CloseTimeout:     config.CloseTimeout,
		AckWaitTimeout:   config.AckWaitTimeout,
		SubscribeTimeout: config.SubscribeTimeout,
		JetStream:        jetStream,
	}
	subscriber, err := watermillnats.NewSubscriber(subscriberConfig, watermill.NopLogger{})
	if err != nil {
		_ = publisher.Close()
		return nil, err
	}

	return &Adapter{
		url:              config.NATSURL,
		publisher:        publisher,
		subscriber:       subscriber,
		subscriberConfig: subscriberConfig,
	}, nil
}

func (adapter *Adapter) Publish(
	ctx context.Context,
	topic string,
	payload []byte,
	metadata map[string]string,
) error {
	// JetStream deduplication is scoped by the complete durable event identity.
	if metadata[constants.ScopeLevel] == "" || metadata[constants.EventID] == "" {
		return errors.New(errorconstants.MissingScopedEventIdentityMessage)
	}
	key, err := json.Marshal([]string{metadata[constants.ScopeLevel], metadata[constants.ProjectID], metadata[constants.TenantID], metadata[constants.EventID]})
	if err != nil {
		return err
	}
	digest := sha256.Sum256(key)
	msg := message.NewMessage(hex.EncodeToString(digest[:]), payload)
	msg.SetContext(ctx)

	for key, value := range metadata {
		msg.Metadata.Set(key, value)
	}

	otel.GetTextMapPropagator().Inject(ctx, propagation.MapCarrier(msg.Metadata))
	spanContext := trace.SpanContextFromContext(ctx)
	if spanContext.IsValid() {
		msg.Metadata.Set(traceIDMetadataKey, spanContext.TraceID().String())
	}

	return adapter.publisher.Publish(topic, msg)
}

func (adapter *Adapter) Consume(
	ctx context.Context,
	topic string,
	handler messagingdto.MessageHandler,
) error {
	subscriber := adapter.subscriber
	if group := inframessaging.ConsumerGroup(ctx); group != "" {
		if !consumerGroupPattern.MatchString(group) {
			return errors.New(errorconstants.InvalidConsumerGroupMessage)
		}
		config := adapter.subscriberConfig
		config.QueueGroupPrefix += "-" + group
		config.JetStream.DurablePrefix += "-" + group
		var err error
		subscriber, err = watermillnats.NewSubscriber(config, watermill.NopLogger{})
		if err != nil {
			return err
		}
		defer subscriber.Close()
	}
	messages, err := subscriber.Subscribe(ctx, topic)
	if err != nil {
		return err
	}

	inframessaging.NotifySubscription(ctx, true)
	defer inframessaging.NotifySubscription(ctx, false)

	for msg := range messages {
		messageContext := otel.GetTextMapPropagator().Extract(
			ctx,
			propagation.MapCarrier(msg.Metadata),
		)

		err := handler(messageContext, messagingdto.Message{
			ID:       msg.UUID,
			Payload:  append([]byte(nil), msg.Payload...),
			Metadata: cloneMetadata(msg.Metadata),
		})
		if err != nil {
			msg.Nack()
			continue
		}

		msg.Ack()
	}

	return ctx.Err()
}

// Health verifies authenticated JetStream access rather than a TCP listener.
func (adapter *Adapter) Health(ctx context.Context) error {
	if ctx == nil {
		return errors.New(errorconstants.MissingBrokerHealthContextMessage)
	}
	probe, cancel := context.WithTimeout(ctx, natsconstants.BrokerHealthTimeout)
	defer cancel()
	if err := probe.Err(); err != nil {
		return err
	}
	deadline, _ := probe.Deadline()
	connection, err := nats.Connect(adapter.url, nats.Timeout(time.Until(deadline)), nats.NoReconnect())
	if err != nil {
		return errors.New(errorconstants.NATSAuthenticationOrConnectionUnavailableMessage)
	}
	defer connection.Close()
	stream, err := connection.JetStream()
	if err != nil {
		return errors.New(errorconstants.JetStreamUnavailableMessage)
	}
	if _, err := stream.AccountInfo(nats.Context(probe)); err != nil {
		return errors.New(errorconstants.JetStreamAccountUnavailableMessage)
	}
	return probe.Err()
}

func (adapter *Adapter) Close() error {
	return errors.Join(adapter.subscriber.Close(), adapter.publisher.Close())
}

func cloneMetadata(metadata message.Metadata) map[string]string {
	result := make(map[string]string, len(metadata))
	for key, value := range metadata {
		result[key] = value
	}
	return result
}
