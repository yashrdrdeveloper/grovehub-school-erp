package impl

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	coretelemetry "grovehub/libs/core/telemetry"
	"grovehub/services/audit/internal/app/services/monitoring/constants"
	"grovehub/services/audit/internal/app/services/monitoring/helpers"
)

func (monitor *monitor) registerMetrics() error {
	meter := coretelemetry.MeterProvider(coretelemetry.ServiceAudit.Key).Meter(constants.MeterName)
	var err error
	monitor.deliveries, err = meter.Int64Counter(constants.DeliveriesMetric, metric.WithUnit(constants.EventUnit))
	if err != nil {
		return err
	}
	monitor.duration, err = meter.Float64Histogram(constants.DurationMetric, metric.WithUnit(constants.DurationUnit))
	if err != nil {
		return err
	}
	monitor.reconnects, err = meter.Int64Counter(constants.InterruptionsMetric, metric.WithUnit(constants.InterruptionUnit))
	if err != nil {
		return err
	}
	gauge, err := meter.Int64ObservableGauge(constants.SubscribedMetric, metric.WithUnit(constants.GaugeUnit))
	if err != nil {
		return err
	}
	ready, err := meter.Int64ObservableGauge(constants.ReadyMetric, metric.WithUnit(constants.GaugeUnit))
	if err != nil {
		return err
	}
	monitor.registration, err = meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		monitor.mu.RLock()
		defer monitor.mu.RUnlock()
		for topic, state := range monitor.topics {
			observer.ObserveInt64(gauge, helpers.BoolValue(state.subscribed && !monitor.closed), metric.WithAttributes(attribute.String(constants.DestinationAttribute, topic)))
		}
		observer.ObserveInt64(ready, helpers.BoolValue(monitor.readyLocked(time.Now())))
		return nil
	}, gauge, ready)
	if err != nil {
		return err
	}
	return nil
}
