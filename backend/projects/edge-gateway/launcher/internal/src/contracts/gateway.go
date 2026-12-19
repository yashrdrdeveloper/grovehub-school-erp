package contracts

import (
	"net/http"

	"google.golang.org/grpc"
)

type GatewayConfig struct {
	HTTPProjects []HTTPProject
	GRPCServices []GRPCService
}

type HTTPProject struct {
	Prefix       string
	Target       string
	ProjectID    string
	SetProjectID bool
}

type GRPCService struct {
	Name      string
	Target    string
	TLSCAFile string
}

type Gateway interface {
	HTTPHandler() http.Handler
	GRPCServerOptions() []grpc.ServerOption
	Close() error
}
