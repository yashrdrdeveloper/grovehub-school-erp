package grpchelpers

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"grovehub/libs/core/edgegateway"
)

func newDirector(serviceConnections map[string]*grpc.ClientConn) func(context.Context, string) (context.Context, grpc.ClientConnInterface, error) {
	return func(ctx context.Context, method string) (context.Context, grpc.ClientConnInterface, error) {
		serviceName, err := serviceNameFromMethod(method)
		if err != nil {
			return ctx, nil, err
		}
		connection := serviceConnections[serviceName]
		if connection == nil {
			return ctx, nil, fmt.Errorf("no gRPC upstream for service %s", serviceName)
		}
		outgoing, err := ForwardMetadata(ctx)
		if err != nil {
			return ctx, nil, err
		}
		return outgoing, connection, nil
	}
}

func serviceNameFromMethod(method string) (string, error) {
	method = strings.TrimPrefix(method, "/")
	separator := strings.LastIndexByte(method, '/')
	if separator <= 0 || separator == len(method)-1 {
		return "", fmt.Errorf("invalid gRPC method %q", method)
	}
	return method[:separator], nil
}

func ForwardMetadata(ctx context.Context) (context.Context, error) {
	incoming, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx, nil
	}
	if !edgegateway.CustomMetadataWithinLimits(incoming) {
		return nil, status.Error(codes.ResourceExhausted, "custom metadata exceeds gateway limits")
	}
	forwarded := metadata.MD{}
	for key, values := range incoming {
		if !edgegateway.IsForwardedHeader(key) && !edgegateway.IsCustomMetadataHeader(key) {
			continue
		}
		forwarded[key] = append([]string(nil), values...)
	}
	return metadata.NewOutgoingContext(ctx, forwarded), nil
}
