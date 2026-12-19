package helpers

import (
	"fmt"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants"
)

func NewHTTPServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: constants.ReadHeaderTimeout,
		ReadTimeout:       constants.ReadTimeout,
		WriteTimeout:      constants.WriteTimeout,
		IdleTimeout:       constants.IdleTimeout,
		MaxHeaderBytes:    constants.MaxHeaderBytes,
	}
}

func NewGRPCServer(options []grpc.ServerOption, enabled bool, certFile, keyFile string) (*grpc.Server, error) {
	serverOptions := append([]grpc.ServerOption(nil), options...)
	if enabled {
		transportCredentials, err := credentials.NewServerTLSFromFile(certFile, keyFile)
		if err != nil {
			return nil, fmt.Errorf("load edge gRPC TLS credentials: %w", err)
		}
		serverOptions = append(serverOptions, grpc.Creds(transportCredentials))
	}
	return grpc.NewServer(serverOptions...), nil
}
