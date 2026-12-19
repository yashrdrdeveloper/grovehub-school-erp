package helpers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"

	"google.golang.org/grpc"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants"
)

func RunLifecycle(ctx context.Context, listeners Listeners, httpServer *http.Server, grpcServer *grpc.Server, logger *slog.Logger) error {
	if logger == nil {
		logger = slog.Default()
	}
	defer CloseListeners(listeners)
	errorsFound := make(chan error, 2)
	var serving sync.WaitGroup
	serveCount := 1
	if listeners.GRPC != nil {
		serveCount++
	}
	serving.Add(serveCount)
	go serveHTTP(httpServer, listeners.HTTP, errorsFound, &serving)
	if listeners.GRPC != nil {
		go serveGRPC(grpcServer, listeners.GRPC, errorsFound, &serving)
	}
	logger.Info("edge gateway listening", "http_address", listeners.HTTP.Addr().String(), "grpc_address", addressOf(listeners.GRPC))

	var result error
	select {
	case result = <-errorsFound:
	case <-ctx.Done():
	}
	shutdownContext, cancel := context.WithTimeout(context.Background(), constants.ShutdownTimeout)
	defer cancel()
	result = errors.Join(result, httpServer.Shutdown(shutdownContext))
	if listeners.GRPC != nil {
		result = errors.Join(result, stopGRPC(shutdownContext, grpcServer))
	}
	serving.Wait()
	return result
}

func serveHTTP(server *http.Server, listener net.Listener, errorsFound chan<- error, serving *sync.WaitGroup) {
	defer serving.Done()
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		errorsFound <- fmt.Errorf("serve edge HTTP: %w", err)
	}
}

func serveGRPC(server *grpc.Server, listener net.Listener, errorsFound chan<- error, serving *sync.WaitGroup) {
	defer serving.Done()
	if err := server.Serve(listener); err != nil && !errors.Is(err, net.ErrClosed) {
		errorsFound <- fmt.Errorf("serve edge gRPC: %w", err)
	}
}

func stopGRPC(ctx context.Context, server *grpc.Server) error {
	stopped := make(chan struct{})
	go func() { server.GracefulStop(); close(stopped) }()
	select {
	case <-stopped:
		return nil
	case <-ctx.Done():
		server.Stop()
		return ctx.Err()
	}
}

func addressOf(listener net.Listener) string {
	if listener == nil {
		return constants.DisabledListener
	}
	return listener.Addr().String()
}
