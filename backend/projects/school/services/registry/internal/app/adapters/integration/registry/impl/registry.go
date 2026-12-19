package impl

import (
	"context"

	integrationclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/registry"
	registryadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/adapters/integration/registry"
	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

type adapter struct {
	client integrationclient.Client
}

var _ registryadapter.Adapter = (*adapter)(nil)

func New(client integrationclient.Client) registryadapter.Adapter {
	return &adapter{client: client}
}

func (a *adapter) GetProject(ctx context.Context, input project.GetRequest) (project.Response, error) {
	return a.client.GetProject(ctx, input)
}

func (a *adapter) ChangeProjectStatus(ctx context.Context, input project.StatusRequest) (project.Response, error) {
	return a.client.ChangeProjectStatus(ctx, input)
}

func (a *adapter) GetTenant(ctx context.Context, input tenant.GetRequest) (tenant.Response, error) {
	return a.client.GetTenant(ctx, input)
}

func (a *adapter) CreateTenant(ctx context.Context, input tenant.CreateRequest) (tenant.Response, error) {
	return a.client.CreateTenant(ctx, input)
}

func (a *adapter) ChangeTenantStatus(ctx context.Context, input tenant.StatusRequest) (tenant.Response, error) {
	return a.client.ChangeTenantStatus(ctx, input)
}
