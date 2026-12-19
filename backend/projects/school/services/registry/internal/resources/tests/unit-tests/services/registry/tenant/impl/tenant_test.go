package impl

import (
	"context"
	"testing"

	registryadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/adapters/integration/registry"
	tenantservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services/registry/tenant/impl"
	projectdto "grovehub/services/registry/client/project/dto"
	tenantdto "grovehub/services/registry/client/tenant/dto"
)

type adapter struct{ projectID string }

var _ registryadapter.Adapter = (*adapter)(nil)

func (*adapter) GetProject(context.Context, projectdto.GetRequest) (projectdto.Response, error) {
	return projectdto.Response{}, nil
}

func (*adapter) ChangeProjectStatus(context.Context, projectdto.StatusRequest) (projectdto.Response, error) {
	return projectdto.Response{}, nil
}

func (a *adapter) GetTenant(_ context.Context, input tenantdto.GetRequest) (tenantdto.Response, error) {
	a.projectID = input.Params.ProjectID
	return tenantdto.Response{ProjectID: input.Params.ProjectID}, nil
}

func (a *adapter) CreateTenant(_ context.Context, input tenantdto.CreateRequest) (tenantdto.Response, error) {
	a.projectID = input.Params.ProjectID
	return tenantdto.Response{ProjectID: input.Params.ProjectID}, nil
}

func (a *adapter) ChangeTenantStatus(_ context.Context, input tenantdto.StatusRequest) (tenantdto.Response, error) {
	a.projectID = input.Params.ProjectID
	return tenantdto.Response{ProjectID: input.Params.ProjectID}, nil
}

func TestTenantOperationsBindConfiguredProjectID(t *testing.T) {
	platform := &adapter{}
	service := tenantservice.New(platform, "school-project")

	operations := []struct {
		name string
		call func() error
	}{
		{name: "get", call: func() error {
			_, err := service.Get(context.Background(), tenantdto.GetRequest{Params: tenantdto.Params{ProjectID: "caller-project"}})
			return err
		}},
		{name: "create", call: func() error {
			_, err := service.Create(context.Background(), tenantdto.CreateRequest{Params: tenantdto.ProjectParams{ProjectID: "caller-project"}})
			return err
		}},
		{name: "change status", call: func() error {
			_, err := service.ChangeStatus(context.Background(), tenantdto.StatusRequest{Params: tenantdto.Params{ProjectID: "caller-project"}})
			return err
		}},
	}
	for _, operation := range operations {
		t.Run(operation.name, func(t *testing.T) {
			if err := operation.call(); err != nil {
				t.Fatal(err)
			}
			if platform.projectID != "school-project" {
				t.Fatalf("operation used project %q, want configured School project", platform.projectID)
			}
		})
	}
}
