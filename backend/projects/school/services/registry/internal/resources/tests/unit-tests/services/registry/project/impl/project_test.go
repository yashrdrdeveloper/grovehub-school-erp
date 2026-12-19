package impl

import (
	"context"
	"testing"

	registryadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/adapters/integration/registry"
	projectservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services/registry/project/impl"
	projectdto "grovehub/services/registry/client/project/dto"
	tenantdto "grovehub/services/registry/client/tenant/dto"
)

type adapter struct{ projectID string }

var _ registryadapter.Adapter = (*adapter)(nil)

func (a *adapter) GetProject(_ context.Context, input projectdto.GetRequest) (projectdto.Response, error) {
	a.projectID = input.Params.ProjectID
	return projectdto.Response{ProjectID: input.Params.ProjectID}, nil
}

func (a *adapter) ChangeProjectStatus(_ context.Context, input projectdto.StatusRequest) (projectdto.Response, error) {
	a.projectID = input.Params.ProjectID
	return projectdto.Response{ProjectID: input.Params.ProjectID}, nil
}

func (*adapter) GetTenant(context.Context, tenantdto.GetRequest) (tenantdto.Response, error) {
	return tenantdto.Response{}, nil
}
func (*adapter) CreateTenant(context.Context, tenantdto.CreateRequest) (tenantdto.Response, error) {
	return tenantdto.Response{}, nil
}
func (*adapter) ChangeTenantStatus(context.Context, tenantdto.StatusRequest) (tenantdto.Response, error) {
	return tenantdto.Response{}, nil
}

func TestProjectOperationsBindConfiguredProjectID(t *testing.T) {
	platform := &adapter{}
	service := projectservice.New(platform, "school-project")

	if _, err := service.Get(context.Background(), projectdto.GetRequest{Params: projectdto.Params{ProjectID: "attacker-project"}}); err != nil {
		t.Fatal(err)
	}
	if platform.projectID != "school-project" {
		t.Fatalf("Get used project %q, want configured School project", platform.projectID)
	}
	if _, err := service.ChangeStatus(context.Background(), projectdto.StatusRequest{Params: projectdto.Params{ProjectID: "attacker-project"}}); err != nil {
		t.Fatal(err)
	}
	if platform.projectID != "school-project" {
		t.Fatalf("ChangeStatus used project %q, want configured School project", platform.projectID)
	}
}
