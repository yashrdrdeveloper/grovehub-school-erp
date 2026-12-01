package impl

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"grovehub/services/audit/internal/app/services/monitoring/constants"
	"grovehub/services/audit/internal/app/services/monitoring/helpers"
)

func (monitor *monitor) Subscription(topic string, ready bool) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	if state, ok := monitor.topics[topic]; ok && !monitor.closed {
		state.subscribed = ready
		monitor.topics[topic] = state
	}
}

func (monitor *monitor) Delivery(ctx context.Context, topic string, outcome string, elapsed time.Duration, err error) {
	monitor.mu.Lock()
	state, known := monitor.topics[topic]
	if known && !monitor.closed {
		state.failed = err != nil
		monitor.topics[topic] = state
	}
	monitor.mu.Unlock()
	if !known {
		return
	}
	outcome = helpers.NormalizeOutcome(outcome, err)
	attrs := metric.WithAttributes(attribute.String(constants.DestinationAttribute, topic), attribute.String(constants.OutcomeAttribute, outcome))
	monitor.deliveries.Add(ctx, 1, attrs)
	monitor.duration.Record(ctx, elapsed.Seconds(), attrs)
}

func (monitor *monitor) Interrupted(ctx context.Context, topic string) {
	monitor.Subscription(topic, false)
	monitor.mu.RLock()
	_, known := monitor.topics[topic]
	monitor.mu.RUnlock()
	if known {
		monitor.reconnects.Add(ctx, 1, metric.WithAttributes(attribute.String(constants.DestinationAttribute, topic)))
	}
}
