package grpchelpers

import (
	"fmt"
	"strings"

	"google.golang.org/grpc"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
)

func createServiceConnections(services []contracts.GRPCService) (map[string]*grpc.ClientConn, map[string]*grpc.ClientConn, error) {
	connections := make(map[string]*grpc.ClientConn)
	serviceConnections := make(map[string]*grpc.ClientConn)
	for _, service := range services {
		name, err := validatedServiceName(service)
		if err != nil {
			CloseGRPCConnections(connections)
			return nil, nil, err
		}
		if _, duplicate := serviceConnections[name]; duplicate {
			CloseGRPCConnections(connections)
			return nil, nil, fmt.Errorf("duplicate gRPC service route %q", name)
		}
		connection, err := connectionForService(service, connections)
		if err != nil {
			CloseGRPCConnections(connections)
			return nil, nil, err
		}
		serviceConnections[name] = connection
	}
	return serviceConnections, connections, nil
}

func validatedServiceName(service contracts.GRPCService) (string, error) {
	name := strings.TrimPrefix(strings.TrimSpace(service.Name), "/")
	if name == "" || strings.ContainsAny(name, " /\\\t\r\n") || strings.TrimSpace(service.Target) == "" {
		return "", fmt.Errorf("invalid gRPC service name %q", service.Name)
	}
	return name, nil
}
