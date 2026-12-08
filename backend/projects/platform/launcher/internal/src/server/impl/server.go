package impl

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"

	"grovehub/launcher/internal/src/server"
	serverconstants "grovehub/launcher/internal/src/server/constants"
)

type httpServer struct {
	address  string
	handler  http.Handler
	logger   *slog.Logger
	draining *atomic.Bool
}

var _ server.Server = (*httpServer)(nil)

func New(address string, handler http.Handler, logger *slog.Logger, draining *atomic.Bool) server.Server {
	return &httpServer{address: address, handler: handler, logger: logger, draining: draining}
}

func (s *httpServer) Run(ctx context.Context) error {
	transport := &http.Server{
		Addr:              s.address,
		Handler:           s.handler,
		ReadHeaderTimeout: serverconstants.ReadHeaderTimeout,
		ReadTimeout:       serverconstants.ReadTimeout,
		WriteTimeout:      serverconstants.WriteTimeout,
		IdleTimeout:       serverconstants.IdleTimeout,
		MaxHeaderBytes:    serverconstants.MaxHeaderBytes,
	}
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf(serverconstants.BindHTTPListenerError, s.address, err)
	}

	return RunLifecycle(ctx, listener, transport, s.logger, s.draining)
}
