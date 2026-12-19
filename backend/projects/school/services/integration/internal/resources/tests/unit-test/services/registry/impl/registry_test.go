package impl

import (
	"context"
	"testing"

	registryadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/registry"
	registryimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/registry/impl"
	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

type adapterStub struct{ projectIDs []string }

func (a *adapterStub) GetProject(_ context.Context, input project.GetRequest) (project.Response, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return project.Response{}, nil
}
func (a *adapterStub) ChangeProjectStatus(_ context.Context, input project.StatusRequest) (project.Response, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return project.Response{}, nil
}
func (a *adapterStub) GetTenant(_ context.Context, input tenant.GetRequest) (tenant.Response, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return tenant.Response{}, nil
}
func (a *adapterStub) CreateTenant(_ context.Context, input tenant.CreateRequest) (tenant.Response, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return tenant.Response{}, nil
}
func (a *adapterStub) ChangeTenantStatus(_ context.Context, input tenant.StatusRequest) (tenant.Response, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return tenant.Response{}, nil
}

var _ registryadapter.Adapter = (*adapterStub)(nil)

func TestRegistryServiceBindsEveryOperationToSchoolProject(t *testing.T) {
	adapter := &adapterStub{}
	service := registryimpl.New(adapter, "school-project")
	ctx := context.Background()
	if _, err := service.GetProject(ctx, project.GetRequest{Params: project.Params{ProjectID: "caller-project"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ChangeProjectStatus(ctx, project.StatusRequest{Params: project.Params{ProjectID: "caller-project"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetTenant(ctx, tenant.GetRequest{Params: tenant.Params{ProjectID: "caller-project", TenantID: "tenant-1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateTenant(ctx, tenant.CreateRequest{Params: tenant.ProjectParams{ProjectID: "caller-project"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ChangeTenantStatus(ctx, tenant.StatusRequest{Params: tenant.Params{ProjectID: "caller-project", TenantID: "tenant-1"}}); err != nil {
		t.Fatal(err)
	}
	if len(adapter.projectIDs) != 5 {
		t.Fatalf("project-scoped calls = %d, want 5", len(adapter.projectIDs))
	}
	for index, projectID := range adapter.projectIDs {
		if projectID != "school-project" {
			t.Errorf("call %d project ID = %q, want school-project", index, projectID)
		}
	}
}
