package impl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	registryimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/registry/impl"
	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

func TestRegistryClientCallsProjectAndTenantOperations(t *testing.T) {
	want := map[string]bool{
		"GET /registry/restricted/projects/project-1":                           false,
		"PATCH /registry/restricted/projects/project-1/status":                  false,
		"GET /registry/restricted/projects/project-1/tenants/tenant-1":          false,
		"POST /registry/restricted/projects/project-1/tenants":                  false,
		"PATCH /registry/restricted/projects/project-1/tenants/tenant-1/status": false,
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		key := request.Method + " " + request.URL.Path
		if _, ok := want[key]; !ok {
			t.Errorf("unexpected Registry request %s", key)
		} else {
			want[key] = true
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer server.Close()
	client, err := registryimpl.New(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	projectParams := project.Params{ProjectID: "project-1"}
	tenantParams := tenant.Params{ProjectID: "project-1", TenantID: "tenant-1"}
	if _, err := client.GetProject(ctx, project.GetRequest{Params: projectParams}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ChangeProjectStatus(ctx, project.StatusRequest{Params: projectParams}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetTenant(ctx, tenant.GetRequest{Params: tenantParams}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.CreateTenant(ctx, tenant.CreateRequest{Params: tenant.ProjectParams{ProjectID: "project-1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ChangeTenantStatus(ctx, tenant.StatusRequest{Params: tenantParams}); err != nil {
		t.Fatal(err)
	}
	for path, called := range want {
		if !called {
			t.Errorf("Registry request %s was not made", path)
		}
	}
}
