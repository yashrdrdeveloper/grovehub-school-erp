package impl

import (
	"context"
	"fmt"
	"log/slog"

	bootstrapcontract "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/bootstrap"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/bootstrap/helpers"
	confighelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/config/helpers"
	serverimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/server/impl"
)

type bootstrap struct{ logger *slog.Logger }

var _ bootstrapcontract.Bootstrap = (*bootstrap)(nil)

func New(logger *slog.Logger) bootstrapcontract.Bootstrap {
	if logger == nil {
		logger = slog.Default()
	}
	return &bootstrap{logger: logger}
}

func (b *bootstrap) Run(ctx context.Context) error {
	cfg, err := confighelpers.FromEnv()
	if err != nil {
		return fmt.Errorf("load edge gateway configuration: %w", err)
	}
	implementation, err := helpers.BuildGateway(cfg)
	if err != nil {
		return fmt.Errorf("build edge gateway: %w", err)
	}
	server := serverimpl.New(cfg.HTTPAddress, cfg.GRPCAddress, implementation.HTTPHandler(), implementation.GRPCServerOptions(), cfg.GRPCCertFile, cfg.GRPCKeyFile, implementation.Close, b.logger)
	return server.Run(ctx)
}
