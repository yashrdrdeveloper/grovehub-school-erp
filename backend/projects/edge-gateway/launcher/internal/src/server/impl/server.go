package impl

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"google.golang.org/grpc"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/server/helpers"
)

type serverImpl struct {
	httpAddress string
	grpcAddress string
	httpHandler http.Handler
	grpcOptions []grpc.ServerOption
	grpcCert    string
	grpcKey     string
	cleanup     func() error
	logger      *slog.Logger
}

var _ contracts.Server = (*serverImpl)(nil)

func New(httpAddress, grpcAddress string, handler http.Handler, grpcOptions []grpc.ServerOption, grpcCert, grpcKey string, cleanup func() error, logger *slog.Logger) contracts.Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &serverImpl{httpAddress: httpAddress, grpcAddress: grpcAddress, httpHandler: handler, grpcOptions: grpcOptions, grpcCert: grpcCert, grpcKey: grpcKey, cleanup: cleanup, logger: logger}
}

func (s *serverImpl) Run(ctx context.Context) (result error) {
	defer func() { result = errors.Join(result, s.closeUpstreams()) }()
	if ctx == nil {
		return errors.New("edge server context required")
	}
	if s.httpHandler == nil {
		return errors.New("edge HTTP handler required")
	}
	listeners, err := helpers.BindListeners(s.httpAddress, s.grpcAddress)
	if err != nil {
		return err
	}
	httpServer := helpers.NewHTTPServer(s.httpAddress, s.httpHandler)
	grpcServer, err := helpers.NewGRPCServer(s.grpcOptions, s.grpcAddress != constants.DisabledGRPCAddress, s.grpcCert, s.grpcKey)
	if err != nil {
		_ = helpers.CloseListeners(listeners)
		return err
	}
	return helpers.RunLifecycle(ctx, listeners, httpServer, grpcServer, s.logger)
}

func (s *serverImpl) closeUpstreams() error {
	if s.cleanup != nil {
		return s.cleanup()
	}
	return nil
}
