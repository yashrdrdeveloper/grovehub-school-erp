package helpers

import (
	"strings"

	"grovehub/libs/core/utils"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants/gateway"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants/gateway/projects"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
)

type projectEnvironment struct {
	name, prefix, httpKey, httpDefault, grpcKey, caKey, servicesKey string
	projectIDKey                                                    string
}

func FromEnv() (contracts.EdgeConfig, error) {
	cfg := contracts.EdgeConfig{
		HTTPAddress:  getEnvironment(gateway.HTTPAddressEnvironment, gateway.DefaultHTTPAddress),
		GRPCAddress:  getEnvironment(gateway.GRPCAddressEnvironment, ""),
		GRPCCertFile: getEnvironment(gateway.GRPCCertEnvironment, ""),
		GRPCKeyFile:  getEnvironment(gateway.GRPCKeyEnvironment, ""),
	}
	for _, environment := range projectEnvironments() {
		project, configured, err := projectFromEnv(environment)
		if err != nil {
			return contracts.EdgeConfig{}, err
		}
		if configured {
			cfg.Projects = append(cfg.Projects, project)
		}
	}
	if err := validateConfig(cfg); err != nil {
		return contracts.EdgeConfig{}, err
	}
	return cfg, nil
}

func projectEnvironments() []projectEnvironment {
	return []projectEnvironment{
		{
			name: projects.PlatformName, prefix: projects.PlatformPrefix,
			httpKey: projects.PlatformHTTPTargetEnv, httpDefault: projects.PlatformDefaultHTTPURL,
			grpcKey: projects.PlatformGRPCTargetEnv, caKey: projects.PlatformGRPCCACertEnv,
			servicesKey: projects.PlatformGRPCServicesEnv,
		},
		{
			name: projects.SchoolName, prefix: projects.SchoolPrefix,
			httpKey: projects.SchoolHTTPTargetEnv, httpDefault: projects.SchoolDefaultHTTPURL,
			grpcKey: projects.SchoolGRPCTargetEnv,
			caKey:   projects.SchoolGRPCCACertEnv, servicesKey: projects.SchoolGRPCServicesEnv,
			projectIDKey: projects.SchoolProjectIDEnv,
		},
		{
			name: projects.InternalToolName, prefix: projects.InternalToolPrefix,
			httpKey: projects.InternalToolHTTPTargetEnv, httpDefault: projects.InternalToolDefaultHTTPURL,
			grpcKey: projects.InternalToolGRPCTargetEnv,
			caKey:   projects.InternalToolGRPCCACertEnv, servicesKey: projects.InternalToolGRPCServicesEnv,
			projectIDKey: projects.InternalToolProjectIDEnv,
		},
	}
}

func getEnvironment(name, fallback string) string {
	return strings.TrimSpace(utils.GetEnvStringOrDefault(name, fallback))
}
