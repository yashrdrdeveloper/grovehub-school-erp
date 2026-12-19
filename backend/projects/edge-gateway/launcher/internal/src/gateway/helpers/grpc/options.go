package grpchelpers

import (
	"github.com/mwitkow/grpc-proxy/proxy"
	"google.golang.org/grpc"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
)

func NewGRPCServerOptions(services []contracts.GRPCService) ([]grpc.ServerOption, []*grpc.ClientConn, error) {
	serviceConnections, connections, err := createServiceConnections(services)
	if err != nil {
		return nil, nil, err
	}
	return []grpc.ServerOption{grpc.UnknownServiceHandler(proxy.TransparentHandler(newDirector(serviceConnections)))}, connectionList(connections), nil
}
