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

// RunLifecycle drains HTTP before returning ownership to the application.
func RunLifecycle(ctx context.Context, listener net.Listener, transport server.Lifecycle, logger *slog.Logger, draining *atomic.Bool) error {
	if ctx == nil {
		return errors.New("server context required")
	}
	edgeService := coretelemetry.ServiceLauncherEdge
	logger.Info(serverconstants.ServerStartedMessage, launchconstants.ServiceLogKey, edgeService.Name, launchconstants.ServiceKeyLogKey, edgeService.Key, launchconstants.AddressLogKey, listener.Addr().String())
	done := make(chan error, 1)
	go func() { done <- transport.Serve(listener) }()
	defer draining.Store(true)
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
		err := transport.Shutdown(shutdown)
		if err != nil {
			err = errors.Join(err, transport.Close())
		}
		select {
		case serveErr := <-done:
			if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
				err = errors.Join(err, fmt.Errorf(serverconstants.ServeHTTPError, serveErr))
			}
		case <-shutdown.Done():
			err = errors.Join(err, shutdown.Err())
		}
		return err
	}
}
