package helpers

import (
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
	gatewayimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/gateway/impl"
)

func CreateHTTPProjects(cfg contracts.EdgeConfig) []contracts.HTTPProject {
	projects := make([]contracts.HTTPProject, 0, len(cfg.Projects))
	for _, project := range cfg.Projects {
		if project.HTTPTarget == nil {
			continue
		}
		projects = append(projects, contracts.HTTPProject{
			Prefix: project.Prefix, Target: project.HTTPTarget.String(),
			ProjectID: project.ProjectID, SetProjectID: project.SetProjectID,
		})
	}
	return projects
}

func CreateGRPCProjects(cfg contracts.EdgeConfig) []contracts.GRPCService {
	services := make([]contracts.GRPCService, 0)
	for _, project := range cfg.Projects {
		for _, service := range project.GRPCServices {
			services = append(services, contracts.GRPCService{Name: service, Target: project.GRPCTarget, TLSCAFile: project.GRPCTLSCAFile})
		}
	}
	return services
}

func BuildGateway(cfg contracts.EdgeConfig) (contracts.Gateway, error) {
	return gatewayimpl.New(contracts.GatewayConfig{HTTPProjects: CreateHTTPProjects(cfg), GRPCServices: CreateGRPCProjects(cfg)})
}
