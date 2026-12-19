package helpers

import (
	"errors"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
)

func validateConfig(cfg contracts.EdgeConfig) error {
	if len(cfg.Projects) == 0 {
		return errors.New("at least one project target is required")
	}
	hasGRPCServices := false
	for _, project := range cfg.Projects {
		hasGRPCServices = hasGRPCServices || len(project.GRPCServices) > 0
	}
	if cfg.GRPCAddress != "" && !hasGRPCServices {
		return errors.New("EDGE_GRPC_ADDR requires at least one configured project gRPC service")
	}
	if hasGRPCServices && cfg.GRPCAddress == "" {
		return errors.New("EDGE_GRPC_ADDR is required when gRPC services are configured")
	}
	if cfg.GRPCAddress != "" && (cfg.GRPCCertFile == "" || cfg.GRPCKeyFile == "") {
		return errors.New("EDGE_GRPC_TLS_CERT_FILE and EDGE_GRPC_TLS_KEY_FILE are required for a TLS gRPC listener")
	}
	return nil
}
