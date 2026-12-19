package impl

import (
	"context"

	registryadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/registry"
	registryservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/registry"
	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

type service struct {
	platform  registryadapter.Adapter
	projectID string
}

var _ registryservice.Service = (*service)(nil)

func New(platform registryadapter.Adapter, projectID string) registryservice.Service {
	return &service{platform: platform, projectID: projectID}
}

func (s *service) GetProject(ctx context.Context, input project.GetRequest) (project.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.GetProject(ctx, input)
}
func (s *service) ChangeProjectStatus(ctx context.Context, input project.StatusRequest) (project.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.ChangeProjectStatus(ctx, input)
}
func (s *service) GetTenant(ctx context.Context, input tenant.GetRequest) (tenant.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.GetTenant(ctx, input)
}
func (s *service) CreateTenant(ctx context.Context, input tenant.CreateRequest) (tenant.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.CreateTenant(ctx, input)
}
func (s *service) ChangeTenantStatus(ctx context.Context, input tenant.StatusRequest) (tenant.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.platform.ChangeTenantStatus(ctx, input)
}
