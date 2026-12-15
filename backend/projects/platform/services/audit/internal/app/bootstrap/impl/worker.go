package impl

import (
	"context"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"

	consumer "grovehub/services/audit/internal/app/events/consumers/activity"
	"grovehub/services/audit/internal/app/services/monitoring"
	"log/slog"

	"gorm.io/gorm"
)

func newWorkers(db *gorm.DB, client messaging.MessagingClient, processor consumer.Consumer, monitor monitoring.Monitor, logger *slog.Logger) []func(context.Context) {
	return []func(context.Context){newProbeWorker(db, client, monitor), newConsumerWorker(logger, client, processor, monitor)}
}
