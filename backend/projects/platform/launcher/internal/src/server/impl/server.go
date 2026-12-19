package impl

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"sync/atomic"

	"google.golang.org/grpc"

	"grovehub/launcher/internal/src/server"
	serverconstants "grovehub/launcher/internal/src/server/constants"
)

type httpServer struct {
	address      string
	handler      http.Handler
	logger       *slog.Logger
	draining     *atomic.Bool
	mu           sync.Mutex
	listener     net.Listener
	grpcAddr     string
	grpcListener net.Listener
	grpcServer   *grpc.Server
	transport    *http.Server
	closed       bool
	serving      bool
}

func NewWithGRPC(address, grpcAddress string, handler http.Handler, grpcServer *grpc.Server, logger *slog.Logger, draining *atomic.Bool) server.Server {
	instance := New(address, handler, logger, draining).(*httpServer)
	instance.grpcAddr = grpcAddress
	instance.grpcServer = grpcServer
	return instance
}

var _ server.Server = (*httpServer)(nil)

func New(address string, handler http.Handler, logger *slog.Logger, draining *atomic.Bool) server.Server {
	return &httpServer{
		address: address, handler: handler, logger: logger, draining: draining,
		transport: &http.Server{
			Addr: address, Handler: handler,
			ReadHeaderTimeout: serverconstants.ReadHeaderTimeout,
			ReadTimeout:       serverconstants.ReadTimeout,
			WriteTimeout:      serverconstants.WriteTimeout,
			IdleTimeout:       serverconstants.IdleTimeout,
			MaxHeaderBytes:    serverconstants.MaxHeaderBytes,
		},
	}
}

func (s *httpServer) Bind() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("HTTP server is closed")
	}
	if s.listener != nil {
		return nil
	}
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf(serverconstants.BindHTTPListenerError, s.address, err)
	}
	if s.grpcServer != nil {
		if s.grpcAddr == "" {
			_ = listener.Close()
			return errors.New("gRPC listener address required")
		}
		grpcListener, grpcErr := net.Listen("tcp", s.grpcAddr)
		if grpcErr != nil {
			_ = listener.Close()
			return fmt.Errorf("bind gRPC listener %s: %w", s.grpcAddr, grpcErr)
		}
		s.grpcListener = grpcListener
	}
	s.listener = listener
	return nil
}

func (s *httpServer) Run(ctx context.Context) error {
	if ctx == nil {
		return errors.New("HTTP server context required")
	}
	if err := s.Bind(); err != nil {
		return err
	}
	s.mu.Lock()
	listener := s.listener
	grpcListener := s.grpcListener
	if s.closed || s.serving {
		s.mu.Unlock()
		return errors.New("HTTP server is not available")
	}
	s.serving = true
	s.mu.Unlock()
	if listener == nil {
		return errors.New("HTTP listener unavailable")
	}
	if s.grpcServer != nil {
		if grpcListener == nil {
			return errors.New("gRPC listener unavailable")
		}
		return RunGRPCLifecycle(ctx, listener, grpcListener, s.transport, s.grpcServer, s.logger, s.draining)
	}
	return RunLifecycle(ctx, listener, s.transport, s.logger, s.draining)
}

func (s *httpServer) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	listener := s.listener
	grpcListener := s.grpcListener
	s.listener = nil
	s.grpcListener = nil
	s.mu.Unlock()
	var err error
	if s.transport != nil {
		err = s.transport.Close()
		if errors.Is(err, net.ErrClosed) || errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
	}
	if listener != nil {
		closeErr := listener.Close()
		if !errors.Is(closeErr, net.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
	}
	if s.grpcServer != nil {
		s.grpcServer.Stop()
	}
	if grpcListener != nil {
		closeErr := grpcListener.Close()
		if !errors.Is(closeErr, net.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
	}
	return err
}
