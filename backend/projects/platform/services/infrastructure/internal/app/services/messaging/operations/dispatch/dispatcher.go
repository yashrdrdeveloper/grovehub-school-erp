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
	dispatchconstants "grovehub/services/infrastructure/internal/app/services/messaging/operations/dispatch/constants"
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
	entries, err := dispatcher.store.Claim(ctx, dispatchconstants.DispatchBatchSize, dispatchconstants.DispatchLease)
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
		publishCtx, cancel := context.WithTimeout(ctx, dispatchconstants.BrokerPublishTimeout)
		err = dispatcher.publisher.Publish(publishCtx, entry.Topic, entry.Payload, metadata)
		cancel()
	}
	if err != nil {
		dispatcher.logger.ErrorContext(ctx, dispatchconstants.DeliveryFailureMessage, dispatchconstants.EventIDLogKey, entry.EventID, dispatchconstants.AttemptLogKey, entry.Attempts, dispatchconstants.ErrorLogKey, err)
		if retryErr := dispatcher.store.MarkRetry(ctx, entry, nextAttempt(time.Now().UTC(), entry.Attempts)); retryErr != nil {
			return errors.Join(err, retryErr)
		}
		return err
	}
	return dispatcher.store.MarkSent(ctx, entry)
}

func nextAttempt(now time.Time, attempts int) time.Time {
	seconds := dispatchconstants.MinimumRetryDelay
	for index := 1; index < attempts && seconds < dispatchconstants.MaximumRetryDelay; index++ {
		seconds *= dispatchconstants.RetryBackoffMultiplier
	}
	if seconds > dispatchconstants.MaximumRetryDelay {
		seconds = dispatchconstants.MaximumRetryDelay
	}
	return now.Add(time.Duration(seconds) * dispatchconstants.RetryDelayUnit)
}

// Run dispatches once per interval and prunes SENT records after 24 hours.
// Pending/retrying events are never deleted and backoff remains durable.
func (dispatcher *Dispatcher) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = dispatchconstants.DefaultDispatchInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	nextPrune := time.Now().UTC().Add(dispatchconstants.PruneCheckInterval)
	for {
		if err := dispatcher.Dispatch(ctx); err != nil && ctx.Err() == nil {
			dispatcher.logger.ErrorContext(ctx, dispatchconstants.DeliveryBatchFailureMessage, dispatchconstants.ErrorLogKey, err)
		}
		if !time.Now().UTC().Before(nextPrune) && ctx.Err() == nil {
			if _, err := dispatcher.store.PruneSent(ctx, time.Now().UTC().Add(-dispatchconstants.SentEventRetention), dispatchconstants.PruneBatchSize); err != nil {
				dispatcher.logger.ErrorContext(ctx, dispatchconstants.RetentionPruneFailureMessage, dispatchconstants.ErrorLogKey, err)
			}
			nextPrune = time.Now().UTC().Add(dispatchconstants.PruneCheckInterval)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
