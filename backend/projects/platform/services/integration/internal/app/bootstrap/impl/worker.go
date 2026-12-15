package impl

import (
	"context"
	"grovehub/services/integration/internal/app/bootstrap/helpers"
	connection "grovehub/services/integration/internal/app/services/connection"
	"log/slog"
)

func newWorkers(connections connection.ConnectionService, logger *slog.Logger, enabled bool) []func(context.Context) {
	if !enabled {
		return nil
	}
	return []func(context.Context){func(ctx context.Context) { helpers.RunWatchRenewal(ctx, connections, logger) }}
}
