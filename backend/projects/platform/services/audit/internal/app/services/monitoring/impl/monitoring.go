package impl

import (
	"sync"
	"time"

	"go.opentelemetry.io/otel/metric"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/services/monitoring"
)

type topicState struct {
	subscribed bool
	failed     bool
}

type monitor struct {
	mu                sync.RWMutex
	topics            map[string]topicState
	probedAt          time.Time
	dependenciesReady bool
	closed            bool
	deliveries        metric.Int64Counter
	duration          metric.Float64Histogram
	reconnects        metric.Int64Counter
	registration      metric.Registration
}

var _ monitoring.Monitor = (*monitor)(nil)

func New(topics []string) (monitoring.Monitor, error) {
	instance := &monitor{topics: make(map[string]topicState, len(topics))}
	for _, topic := range topics {
		instance.topics[topic] = topicState{}
	}

	if err := instance.registerMetrics(); err != nil {
		return nil, err
	}

	return instance, nil
}

func (monitor *monitor) Close() {
	monitor.mu.Lock()
	if monitor.closed {
		monitor.mu.Unlock()
		return
	}
	monitor.closed = true
	monitor.mu.Unlock()
	if utils.IsNotNull(monitor.registration) {
		_ = monitor.registration.Unregister()
	}
}
