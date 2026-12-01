package impl

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/services/monitoring"
	"grovehub/services/infrastructure/client/messaging"
)

type probeWorker struct {
	db      *gorm.DB
	client  messaging.MessagingClient
	monitor *monitoring.Monitor
}

var _ worker = (*probeWorker)(nil)

func newProbeWorker(db *gorm.DB, client messaging.MessagingClient, monitor *monitoring.Monitor) worker {
	return &probeWorker{db: db, client: client, monitor: monitor}
}

func (w *probeWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(monitoring.ProbeInterval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		w.probe(ctx)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *probeWorker) probe(ctx context.Context) {
	bounded, cancel := context.WithTimeout(ctx, monitoring.ProbeTimeout)
	defer cancel()

	sqlDB, err := w.db.DB()
	ready := err == nil && sqlDB.PingContext(bounded) == nil && w.client.Health(bounded) == nil
	w.monitor.Probe(time.Now(), ready)
}
