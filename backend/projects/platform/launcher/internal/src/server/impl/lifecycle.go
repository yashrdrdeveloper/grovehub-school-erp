package impl

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"

	launchconstants "grovehub/launcher/internal/src/constants"
	"grovehub/launcher/internal/src/server"
	serverconstants "grovehub/launcher/internal/src/server/constants"
	coretelemetry "grovehub/libs/core/telemetry"
)

// RunLifecycle owns serving and graceful shutdown for a bound listener.
func RunLifecycle(ctx context.Context, listener net.Listener, transport server.Lifecycle, logger *slog.Logger, draining *atomic.Bool) error {
	edgeService := coretelemetry.ServiceLauncherEdge
	logger.Info(serverconstants.ServerStartedMessage, launchconstants.ServiceLogKey, edgeService.Name, launchconstants.ServiceKeyLogKey, edgeService.Key, launchconstants.AddressLogKey, listener.Addr().String())
	done := make(chan error, 1)
	go func() {
		done <- transport.Serve(listener)
	}()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf(serverconstants.ServeHTTPError, err)
		}
		return nil
	case <-ctx.Done():
		draining.Store(true)
		shutdown, cancel := context.WithTimeout(context.Background(), serverconstants.ShutdownTimeout)
		defer cancel()
		if err := transport.Shutdown(shutdown); err != nil {
			_ = transport.Close()
			return err
		}
		return nil
	}
}
