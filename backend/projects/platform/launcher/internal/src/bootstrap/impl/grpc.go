package impl

import (
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"grovehub/launcher/internal/src/config"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

func newGRPCServer(configuration config.Config, runtimes []platformbootstrap.Runtime) (*grpc.Server, bool, error) {
	var hasServices bool
	for _, runtime := range runtimes {
		if _, ok := runtime.(platformbootstrap.GRPCRegistrar); ok {
			hasServices = true
			break
		}
	}
	if !hasServices {
		if configuration.GRPCAddress != "" {
			return nil, false, errors.New("GROOVEHUB_GRPC_ADDR is configured but no Platform service registered gRPC methods")
		}
		return nil, false, nil
	}
	if configuration.GRPCAddress == "" {
		return nil, false, errors.New("Platform gRPC methods are registered but GROOVEHUB_GRPC_ADDR is not configured")
	}
	serverCredentials, err := credentials.NewServerTLSFromFile(configuration.GRPCTLSCertFile, configuration.GRPCTLSKeyFile)
	if err != nil {
		return nil, false, err
	}
	server := grpc.NewServer(grpc.Creds(serverCredentials))
	for _, runtime := range runtimes {
		if registrar, ok := runtime.(platformbootstrap.GRPCRegistrar); ok {
			registrar.RegisterGRPC(server)
		}
	}
	return server, true, nil
}
