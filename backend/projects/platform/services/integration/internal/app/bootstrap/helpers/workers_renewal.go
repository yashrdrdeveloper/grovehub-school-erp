package helpers

import (
	"context"
	connection "grovehub/services/integration/internal/app/services/connection"
	"log/slog"
	"time"

	bootstrapconstants "grovehub/services/integration/internal/app/bootstrap/constants"
)

func RunWatchRenewal(ctx context.Context, connections connection.ConnectionService, logger *slog.Logger) {

	for ctx.Err() == nil {
		renewalCtx, stopRenewal := context.WithTimeout(ctx, bootstrapconstants.WatchRenewalTimeout)
		if err := connections.RenewExpiring(renewalCtx); err != nil && ctx.Err() == nil {
			logger.Warn(bootstrapconstants.WatchRenewalIncompleteMessage)
		}
		stopRenewal()
		timer := time.NewTimer(bootstrapconstants.WatchRenewalInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
