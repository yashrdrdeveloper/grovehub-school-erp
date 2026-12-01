package impl

import (
	"context"
	"log/slog"
	"time"

	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/events/projection"
	"grovehub/services/audit/internal/app/services/monitoring"
	"grovehub/services/infrastructure/client/messaging"
)

type deliveryProcessor interface {
	Process(context.Context, string, messaging.Message) (string, error)
}

type consumerWorker struct {
	logger    *slog.Logger
	client    messaging.MessagingClient
	processor deliveryProcessor
	monitor   monitoring.Monitor
}

var _ worker = (*consumerWorker)(nil)

func newConsumerWorker(logger *slog.Logger, client messaging.MessagingClient, processor deliveryProcessor, monitor monitoring.Monitor) worker {
	return &consumerWorker{logger: logger, client: client, processor: processor, monitor: monitor}
}

func (w *consumerWorker) Run(ctx context.Context) {
	topic := events.ActivityTopic
	for ctx.Err() == nil {
		subscription := messaging.WithSubscriptionObserver(
			messaging.WithConsumerGroup(ctx, constants.ServiceName),
			func(ready bool) { w.monitor.Subscription(topic, ready) },
		)

		_ = w.client.Consume(subscription, topic, w.process)
		w.monitor.Subscription(topic, false)

		if ctx.Err() != nil {
			return
		}

		w.monitor.Interrupted(ctx, topic)
		w.logger.Warn(constants.SubscriptionInterrupted, constants.TopicAttribute, topic)

		select {
		case <-ctx.Done():
			return
		case <-time.After(constants.SubscriptionRetryInterval):
		}
	}
}

func (w *consumerWorker) process(ctx context.Context, message messaging.Message) error {
	started := time.Now()
	outcome, err := w.processor.Process(ctx, projection.DeliveryType(message.Metadata), message)
	w.monitor.Delivery(ctx, events.ActivityTopic, outcome, time.Since(started), err)

	if err != nil {
		w.logger.Warn(constants.EventNotPersisted, constants.TopicAttribute, events.ActivityTopic)
	}

	return err
}
