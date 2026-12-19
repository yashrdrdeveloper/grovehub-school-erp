package impl

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"

	serverconstants "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher/internal/src/server/constants"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher/internal/src/server"
)

type httpServer struct {
	address   string
	handler   http.Handler
	logger    *slog.Logger
	mu        sync.Mutex
	listener  net.Listener
	transport *http.Server
	closed    bool
	serving   bool
}

var _ server.Server = (*httpServer)(nil)

func New(address string, handler http.Handler, logger *slog.Logger) server.Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &httpServer{
		address: address, handler: handler, logger: logger,
		transport: &http.Server{
			Addr: address, Handler: handler,
			ReadHeaderTimeout: serverconstants.ReadHeaderTimeout, ReadTimeout: serverconstants.ReadTimeout,
			WriteTimeout: serverconstants.WriteTimeout, IdleTimeout: serverconstants.IdleTimeout,
			MaxHeaderBytes: serverconstants.MaxHeaderBytes,
		},
	}
}

func (s *httpServer) Bind() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("Internal Tool HTTP server is closed")
	}
	if s.listener != nil {
		return nil
	}
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf("bind Internal Tool HTTP listener %s: %w", s.address, err)
	}
	s.listener = listener
	return nil
}

func (s *httpServer) Run(ctx context.Context) error {
	if ctx == nil {
		return errors.New("Internal Tool HTTP server context required")
	}
	if err := s.Bind(); err != nil {
		return err
	}
	s.mu.Lock()
	listener := s.listener
	if s.closed || s.serving || listener == nil {
		s.mu.Unlock()
		return errors.New("Internal Tool HTTP server is unavailable")
	}
	s.serving = true
	s.mu.Unlock()

	s.logger.Info("Internal Tool HTTP server listening", "address", listener.Addr().String())
	done := make(chan error, 1)
	go func() { done <- s.transport.Serve(listener) }()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve Internal Tool HTTP: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), serverconstants.ShutdownTimeout)
		defer cancel()
		shutdownErr := s.transport.Shutdown(shutdown)
		if shutdownErr != nil {
			_ = s.transport.Close()
		}
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				return errors.Join(shutdownErr, err)
			}
			return shutdownErr
		case <-shutdown.Done():
			return errors.Join(shutdownErr, shutdown.Err())
		}
	}
}

func (s *httpServer) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	listener := s.listener
	s.listener = nil
	s.mu.Unlock()
	var result error
	if s.transport != nil {
		if err := s.transport.Close(); err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			result = err
		}
	}
	if listener != nil {
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			result = errors.Join(result, err)
		}
	}
	return result
}
