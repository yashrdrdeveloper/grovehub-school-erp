package impl

import (
	"context"
	"testing"

	platformaudit "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/audit"
	auditserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/audit/impl"
	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

type adapterStub struct {
	input      auditactivity.SearchRequest
	projectIDs []string
	calls      int
}

func (a *adapterStub) SearchActivity(_ context.Context, input auditactivity.SearchRequest) (auditactivity.Page, error) {
	a.calls++
	a.input = input
	return auditactivity.Page{Items: []auditactivity.ActivityResponse{{AuditID: "audit-1"}}}, nil
}
func (a *adapterStub) WriteProjectActivity(_ context.Context, input auditproject.WriteRequest) (auditproject.Empty, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return auditproject.Empty{}, nil
}
func (a *adapterStub) SearchProjectActivities(_ context.Context, input auditproject.SearchRequest) (auditproject.SearchPage, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return auditproject.SearchPage{}, nil
}
func (a *adapterStub) WriteReceipt(_ context.Context, input auditreceipt.WriteRequest) (auditreceipt.Empty, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return auditreceipt.Empty{}, nil
}
func (a *adapterStub) GetReceipt(_ context.Context, input auditreceipt.GetRequest) (auditreceipt.Response, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return auditreceipt.Response{}, nil
}
func (a *adapterStub) SearchReceipts(_ context.Context, input auditreceipt.SearchRequest) (auditreceipt.SearchPage, error) {
	a.projectIDs = append(a.projectIDs, input.Params.ProjectID)
	return auditreceipt.SearchPage{}, nil
}

var _ platformaudit.Adapter = (*adapterStub)(nil)

func TestSearchActivityDelegatesPlatformDTOAndResult(t *testing.T) {
	adapter := &adapterStub{}
	service := auditserviceimpl.New(adapter, "school-project")
	input := auditactivity.SearchRequest{RequestBody: auditactivity.Search{Scope: "ME"}}
	result, err := service.SearchActivity(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if adapter.calls != 1 || adapter.input.RequestBody.Scope != "ME" || len(result.Items) != 1 || result.Items[0].AuditID != "audit-1" {
		t.Fatalf("adapter input=%+v calls=%d result=%+v", adapter.input, adapter.calls, result)
	}
}

func TestProjectScopedAuditOperationsAlwaysUseSchoolProjectID(t *testing.T) {
	adapter := &adapterStub{}
	service := auditserviceimpl.New(adapter, "school-project")
	_, _ = service.WriteProjectActivity(context.Background(), auditproject.WriteRequest{Params: auditproject.Params{ProjectID: "caller-project"}})
	_, _ = service.SearchProjectActivities(context.Background(), auditproject.SearchRequest{Params: auditproject.Params{ProjectID: "caller-project"}})
	_, _ = service.WriteReceipt(context.Background(), auditreceipt.WriteRequest{Params: auditreceipt.Params{ProjectID: "caller-project", TenantID: "tenant-1"}})
	_, _ = service.GetReceipt(context.Background(), auditreceipt.GetRequest{Params: auditreceipt.GetParams{ProjectID: "caller-project", TenantID: "tenant-1", ExecutionID: "execution-1"}})
	_, _ = service.SearchReceipts(context.Background(), auditreceipt.SearchRequest{Params: auditreceipt.Params{ProjectID: "caller-project", TenantID: "tenant-1"}})
	if len(adapter.projectIDs) != 5 {
		t.Fatalf("project-scoped calls = %d, want 5", len(adapter.projectIDs))
	}
	for index, projectID := range adapter.projectIDs {
		if projectID != "school-project" {
			t.Errorf("call %d project ID = %q, want school-project", index, projectID)
		}
	}
}
