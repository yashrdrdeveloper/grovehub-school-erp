package impl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	inframessaging "grovehub/services/infrastructure/client/messaging"
	"grovehub/services/infrastructure/client/messaging/constants"
	errorconstants "grovehub/services/infrastructure/internal/app/constants/error"
	"net"
	"regexp"
	"sync/atomic"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	watermillnats "github.com/ThreeDotsLabs/watermill-nats/v2/pkg/nats"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	natscontract "grovehub/services/infrastructure/internal/app/adapters/messaging"
	natsconstants "grovehub/services/infrastructure/internal/app/adapters/messaging/nats/constants"
	infrastructureconfig "grovehub/services/infrastructure/internal/app/config/messaging"
)

// NATS implements the service-owned messaging adapter contract.

const traceIDMetadataKey = "X-Trace-ID"

var consumerGroupPattern = regexp.MustCompile(natsconstants.ConsumerGroupPattern)

var _ natscontract.MessagingAdapter = (*Adapter)(nil)

// @Strategy
type Adapter struct {
	url              string
	publisher        message.Publisher
	subscriberConfig watermillnats.SubscriberConfig
}

// connectDialer observes construction cancellation. Once connected, NATS may
// reconnect independently of the construction context.
type connectDialer struct {
	ctx       context.Context
	dialer    net.Dialer
	connected atomic.Bool
}

func (d *connectDialer) Dial(network, address string) (net.Conn, error) {
	ctx := d.ctx
	if d.connected.Load() {
		ctx = context.Background()
	}
	return d.dialer.DialContext(ctx, network, address)
}

func New(ctx context.Context, config infrastructureconfig.Messaging) (*Adapter, error) {
	if ctx == nil {
		return nil, errors.New(errorconstants.MissingMessagingConsumerDependenciesMessage)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	timeout := nats.DefaultTimeout
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < timeout {
		timeout = time.Until(deadline)
	}
	if timeout <= 0 {
		return nil, context.DeadlineExceeded
	}
	dialer := &connectDialer{ctx: ctx, dialer: net.Dialer{Timeout: timeout}}
	jetStream := watermillnats.JetStreamConfig{
		AutoProvision: true,
		TrackMsgID:    true,
		AckAsync:      false,
		DurablePrefix: config.DurablePrefix,
	}

	publisher, err := watermillnats.NewPublisher(
		watermillnats.PublisherConfig{
			URL:         config.NATSURL,
			NatsOptions: []nats.Option{nats.Timeout(timeout), nats.SetCustomDialer(dialer)},
			JetStream:   jetStream,
		},
		watermill.NopLogger{},
	)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}

	dialer.connected.Store(true)
	// The SDK's synchronous handshake has a timeout but no context API.
	if err := ctx.Err(); err != nil {
		_ = publisher.Close()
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
	return &Adapter{
		url:              config.NATSURL,
		publisher:        publisher,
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
	handler inframessaging.Handler,
) error {
	if adapter == nil || adapter.publisher == nil || ctx == nil || handler == nil {
		return errors.New(errorconstants.MissingMessagingConsumerDependenciesMessage)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	config := adapter.subscriberConfig
	if group := inframessaging.ConsumerGroup(ctx); group != "" {
		if !consumerGroupPattern.MatchString(group) {
			return errors.New(errorconstants.InvalidConsumerGroupMessage)
		}
		config.QueueGroupPrefix += "-" + group
		config.JetStream.DurablePrefix += "-" + group
	}
	durable := config.JetStream.CalculateDurableName(topic)
	if durable == "" {
		return errors.New(errorconstants.InvalidConsumerGroupMessage)
	}
	if err := adapter.ensureDurableConsumer(ctx, topic, config.QueueGroupPrefix, durable, config.AckWaitTimeout, config.SubscribeTimeout); err != nil {
		return err
	}
	// Watermill's nats.Durable subscription deletes the consumer on unsubscribe.
	// Bind marks it as externally owned so cancellation retains its ack floor.
	config.JetStream.SubscribeOptions = append(append([]nats.SubOpt(nil), config.JetStream.SubscribeOptions...), nats.Bind(topic, durable))
	subscriber, err := watermillnats.NewSubscriber(config, watermill.NopLogger{})
	if err != nil {
		return err
	}
	defer subscriber.Close()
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

		err := handler(messageContext, inframessaging.Message{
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
	if adapter == nil || adapter.publisher == nil {
		return nil
	}
	return adapter.publisher.Close()
}

func (adapter *Adapter) ensureDurableConsumer(ctx context.Context, topic, queue, durable string, ackWait, subscribeTimeout time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if subscribeTimeout <= 0 {
		subscribeTimeout = 5 * time.Second
	}
	connection, err := nats.Connect(adapter.url, nats.NoReconnect(), nats.Timeout(subscribeTimeout))
	if err != nil {
		return err
	}
	defer connection.Close()
	js, err := connection.JetStream()
	if err != nil {
		return err
	}
	if _, err := js.StreamInfo(topic, nats.Context(ctx)); err != nil {
		if !errors.Is(err, nats.ErrStreamNotFound) {
			return err
		}
		if _, err := js.AddStream(&nats.StreamConfig{Name: topic, Subjects: []string{topic}}, nats.Context(ctx)); err != nil {
			if _, infoErr := js.StreamInfo(topic, nats.Context(ctx)); infoErr != nil {
				return err
			}
		}
	}
	if _, err := js.ConsumerInfo(topic, durable, nats.Context(ctx)); err == nil {
		return nil
	} else if !errors.Is(err, nats.ErrConsumerNotFound) {
		return err
	}
	config := &nats.ConsumerConfig{
		Durable: durable, Name: durable, DeliverPolicy: nats.DeliverAllPolicy,
		AckPolicy: nats.AckExplicitPolicy, AckWait: ackWait, MaxDeliver: -1,
		FilterSubject: topic, DeliverSubject: nats.NewInbox(), DeliverGroup: queue,
	}
	if _, err := js.AddConsumer(topic, config, nats.Context(ctx)); err != nil {
		if _, infoErr := js.ConsumerInfo(topic, durable, nats.Context(ctx)); infoErr == nil {
			return nil
		}
		return err
	}
	return nil
}

func cloneMetadata(metadata message.Metadata) map[string]string {
	result := make(map[string]string, len(metadata))
	for key, value := range metadata {
		result[key] = value
	}
	return result
}
