package impl

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync/atomic"

	"google.golang.org/grpc"

	launchconstants "grovehub/launcher/internal/src/constants"
	"grovehub/launcher/internal/src/server"
	serverconstants "grovehub/launcher/internal/src/server/constants"
	coretelemetry "grovehub/libs/core/telemetry"
)

func RunGRPCLifecycle(ctx context.Context, httpListener, grpcListener net.Listener, httpTransport server.Lifecycle, grpcTransport *grpc.Server, logger *slog.Logger, draining *atomic.Bool) error {
	if ctx == nil || httpListener == nil || grpcListener == nil || httpTransport == nil || grpcTransport == nil {
		return errors.New("HTTP and gRPC lifecycle dependencies required")
	}
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan error, 2)
	go func() { results <- RunLifecycle(child, httpListener, httpTransport, logger, draining) }()
	go func() { results <- runGRPC(child, grpcListener, grpcTransport, logger, draining) }()
	first := <-results
	cancel()
	second := <-results
	return errors.Join(first, second)
}

func runGRPC(ctx context.Context, listener net.Listener, transport *grpc.Server, logger *slog.Logger, draining *atomic.Bool) error {
	if ctx == nil {
		return errors.New("gRPC server context required")
	}
	service := coretelemetry.ServiceLauncherEdge
	logger.Info(serverconstants.ServerStartedMessage, launchconstants.ServiceLogKey, service.Name, launchconstants.ServiceKeyLogKey, service.Key, launchconstants.AddressLogKey, listener.Addr().String(), "protocol", "grpc")
	done := make(chan error, 1)
	go func() { done <- transport.Serve(listener) }()
	defer draining.Store(true)
	select {
	case err := <-done:
		transport.Stop()
		if err != nil && !errors.Is(err, net.ErrClosed) && !errors.Is(err, grpc.ErrServerStopped) {
			return fmt.Errorf("serve gRPC: %w", err)
		}
		return nil
	case <-ctx.Done():
		draining.Store(true)
		stopped := make(chan struct{})
		go func() { transport.GracefulStop(); close(stopped) }()
		shutdown, cancel := context.WithTimeout(context.Background(), serverconstants.ShutdownTimeout)
		defer cancel()
		select {
		case <-stopped:
		case <-shutdown.Done():
			transport.Stop()
			return shutdown.Err()
		}
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, net.ErrClosed) && !errors.Is(err, grpc.ErrServerStopped) {
				return fmt.Errorf("serve gRPC: %w", err)
			}
			return nil
		case <-shutdown.Done():
			transport.Stop()
			return shutdown.Err()
		}
	}
}
