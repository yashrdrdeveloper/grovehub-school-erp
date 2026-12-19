package grpchelpers

import (
	"crypto/tls"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
)

func connectionForService(service contracts.GRPCService, connections map[string]*grpc.ClientConn) (*grpc.ClientConn, error) {
	key := service.Target + "\x00" + service.TLSCAFile
	if connection := connections[key]; connection != nil {
		return connection, nil
	}
	transportCredentials, err := upstreamCredentials(service.TLSCAFile)
	if err != nil {
		return nil, fmt.Errorf("load gRPC upstream TLS roots: %w", err)
	}
	connection, err := grpc.NewClient(service.Target, grpc.WithTransportCredentials(transportCredentials))
	if err != nil {
		return nil, fmt.Errorf("create gRPC upstream connection: %w", err)
	}
	connections[key] = connection
	return connection, nil
}

func upstreamCredentials(caFile string) (credentials.TransportCredentials, error) {
	if caFile != "" {
		return credentials.NewClientTLSFromFile(caFile, "")
	}
	return credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12}), nil
}

func CloseGRPCConnections(connections map[string]*grpc.ClientConn) {
	for _, connection := range connections {
		_ = connection.Close()
	}
}

func connectionList(connections map[string]*grpc.ClientConn) []*grpc.ClientConn {
	result := make([]*grpc.ClientConn, 0, len(connections))
	for _, connection := range connections {
		result = append(result, connection)
	}
	return result
}
