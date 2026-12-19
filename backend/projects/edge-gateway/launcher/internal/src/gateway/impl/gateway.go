package impl

import (
	"errors"
	"net/http"

	"google.golang.org/grpc"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
	grpchelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/gateway/helpers/grpc"
	httphelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/gateway/helpers/http"
)

type gatewayImpl struct {
	http      http.Handler
	grpc      []grpc.ServerOption
	upstreams []*grpc.ClientConn
}

var _ contracts.Gateway = (*gatewayImpl)(nil)

func New(config contracts.GatewayConfig) (contracts.Gateway, error) {
	httpHandler, err := httphelpers.NewHTTPHandler(config.HTTPProjects)
	if err != nil {
		return nil, err
	}
	grpcOptions, upstreams, err := grpchelpers.NewGRPCServerOptions(config.GRPCServices)
	if err != nil {
		return nil, err
	}
	return &gatewayImpl{http: httpHandler, grpc: grpcOptions, upstreams: upstreams}, nil
}

func (g *gatewayImpl) HTTPHandler() http.Handler { return g.http }

func (g *gatewayImpl) GRPCServerOptions() []grpc.ServerOption {
	return append([]grpc.ServerOption(nil), g.grpc...)
}

func (g *gatewayImpl) Close() error {
	var result error
	for _, connection := range g.upstreams {
		result = errors.Join(result, connection.Close())
	}
	return result
}
