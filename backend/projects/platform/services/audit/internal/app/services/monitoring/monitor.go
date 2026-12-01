// Package monitoring defines process-local Audit readiness and delivery monitoring.
package monitoring

import (
	"context"
	"time"
)

// Monitor tracks dependency probes, subscriptions and delivery outcomes.
type Monitor interface {
	Subscription(topic string, ready bool)
	Delivery(ctx context.Context, topic string, outcome string, elapsed time.Duration, err error)
	Interrupted(ctx context.Context, topic string)
	Probe(at time.Time, ready bool)
	Ready() bool
	Close()
}
