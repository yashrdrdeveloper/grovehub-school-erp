package impl

import (
	"context"

	registryadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/adapters/integration/registry"
	tenantservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services/registry/tenant"
	tenantdto "grovehub/services/registry/client/tenant/dto"
)

type service struct {
	registry  registryadapter.Adapter
	projectID string
}

var _ tenantservice.Service = (*service)(nil)

func New(registry registryadapter.Adapter, projectID string) tenantservice.Service {
	return &service{registry: registry, projectID: projectID}
}

func (s *service) Get(ctx context.Context, input tenantdto.GetRequest) (tenantdto.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.registry.GetTenant(ctx, input)
}

func (s *service) Create(ctx context.Context, input tenantdto.CreateRequest) (tenantdto.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.registry.CreateTenant(ctx, input)
}

func (s *service) ChangeStatus(ctx context.Context, input tenantdto.StatusRequest) (tenantdto.Response, error) {
	input.Params.ProjectID = s.projectID
	return s.registry.ChangeTenantStatus(ctx, input)
}
