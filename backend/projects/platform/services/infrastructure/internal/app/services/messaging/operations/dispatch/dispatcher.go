package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	client "grovehub/services/infrastructure/client/messaging"
	"grovehub/services/infrastructure/internal/app/entity"
	repository "grovehub/services/infrastructure/internal/app/repository/messaging"
)

// Dispatcher reliably publishes an event at least once. Consumers must
// deduplicate by event ID; a broker ack and PostgreSQL update aren't atomic.
type Dispatcher struct {
	store     repository.Repository
	publisher client.Publisher
	logger    *slog.Logger
}

func NewDispatcher(store repository.Repository, publisher client.Publisher, logger *slog.Logger) *Dispatcher {
	if logger == nil {
		logger = slog.Default()
	}
	return &Dispatcher{store: store, publisher: publisher, logger: logger}
}

func (dispatcher *Dispatcher) Dispatch(ctx context.Context) error {
	entries, err := dispatcher.store.Claim(ctx, dispatchBatchSize, dispatchLease)
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if err := dispatcher.deliver(ctx, entry); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (dispatcher *Dispatcher) deliver(ctx context.Context, entry entity.Messaging) error {
	metadata := map[string]string{}
	err := json.Unmarshal(entry.Metadata, &metadata)
	if err == nil {
		publishCtx, cancel := context.WithTimeout(ctx, brokerPublishTimeout)
		err = dispatcher.publisher.Publish(publishCtx, entry.Topic, entry.Payload, metadata)
		cancel()
	}
	if err != nil {
		dispatcher.logger.ErrorContext(ctx, deliveryFailureMessage, eventIDLogKey, entry.EventID, attemptLogKey, entry.Attempts, errorLogKey, err)
		if retryErr := dispatcher.store.MarkRetry(ctx, entry); retryErr != nil {
			return errors.Join(err, retryErr)
		}
		return err
	}
	return dispatcher.store.MarkSent(ctx, entry)
}

// Run dispatches once per interval and prunes SENT records after 24 hours.
// Pending/retrying events are never deleted and backoff remains durable.
func (dispatcher *Dispatcher) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = defaultDispatchInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	nextPrune := time.Now().UTC().Add(pruneCheckInterval)
	for {
		if err := dispatcher.Dispatch(ctx); err != nil && ctx.Err() == nil {
			dispatcher.logger.ErrorContext(ctx, deliveryBatchFailureMessage, errorLogKey, err)
		}
		if !time.Now().UTC().Before(nextPrune) && ctx.Err() == nil {
			if _, err := dispatcher.store.PruneSent(ctx, time.Now().UTC().Add(-sentEventRetention), pruneBatchSize); err != nil {
				dispatcher.logger.ErrorContext(ctx, retentionPruneFailureMessage, errorLogKey, err)
			}
			nextPrune = time.Now().UTC().Add(pruneCheckInterval)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
