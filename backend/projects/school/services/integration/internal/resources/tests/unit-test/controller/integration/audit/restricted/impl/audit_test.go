package impl

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	auditcontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/audit/restricted/impl"
	coreannotation "grovehub/libs/core/annotation"
	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

type serviceStub struct {
	input           auditactivity.SearchRequest
	calls           int
	projectWrites   int
	projectSearches int
	receiptWrites   int
	receiptGets     int
	receiptSearches int
}

func (s *serviceStub) SearchActivity(_ context.Context, input auditactivity.SearchRequest) (auditactivity.Page, error) {
	s.calls++
	s.input = input
	return auditactivity.Page{}, nil
}
func (s *serviceStub) WriteProjectActivity(_ context.Context, _ auditproject.WriteRequest) (auditproject.Empty, error) {
	s.projectWrites++
	return auditproject.Empty{}, nil
}
func (s *serviceStub) SearchProjectActivities(_ context.Context, _ auditproject.SearchRequest) (auditproject.SearchPage, error) {
	s.projectSearches++
	return auditproject.SearchPage{}, nil
}
func (s *serviceStub) WriteReceipt(_ context.Context, _ auditreceipt.WriteRequest) (auditreceipt.Empty, error) {
	s.receiptWrites++
	return auditreceipt.Empty{}, nil
}
func (s *serviceStub) GetReceipt(_ context.Context, input auditreceipt.GetRequest) (auditreceipt.Response, error) {
	s.receiptGets++
	return auditreceipt.Response{ExecutionID: input.Params.ExecutionID}, nil
}
func (s *serviceStub) SearchReceipts(_ context.Context, _ auditreceipt.SearchRequest) (auditreceipt.SearchPage, error) {
	s.receiptSearches++
	return auditreceipt.SearchPage{}, nil
}

func TestProjectActivityAndReceiptOperationsDelegate(t *testing.T) {
	service := &serviceStub{}
	controller := auditcontrollerimpl.New(service)
	makeRequest := func(method, path, body string) (*httptest.ResponseRecorder, *http.Request) {
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.SetPathValue("projectId", "project-1")
		request.SetPathValue("tenantId", "tenant-1")
		request.SetPathValue("executionId", "execution-1")
		response := httptest.NewRecorder()
		return response, request
	}

	response, request := makeRequest(http.MethodPost, "/projects/project-1/activities", `{"eventId":"event-1","actorId":"actor-1","resourceId":"class-1","operation":"updated","occurredAt":"2026-12-20T12:00:00Z"}`)
	controller.WriteProjectActivity(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("project activity write status = %d, body=%s", response.Code, response.Body.String())
	}

	response, request = makeRequest(http.MethodPost, "/projects/project-1/activities/search", `{"pageNumber":1,"rowSize":10}`)
	controller.SearchProjectActivities(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("project activity search status = %d, body=%s", response.Code, response.Body.String())
	}

	response, request = makeRequest(http.MethodPost, "/projects/project-1/tenants/tenant-1/mutation-receipts", `{"executionId":"execution-1","resourceType":"class","resourceId":"class-1","operation":"updated","occurredAt":"2026-12-20T12:00:00Z"}`)
	controller.WriteReceipt(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("receipt write status = %d, body=%s", response.Code, response.Body.String())
	}

	response, request = makeRequest(http.MethodGet, "/projects/project-1/tenants/tenant-1/mutation-receipts/execution-1", "")
	controller.GetReceipt(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"executionId":"execution-1"`) {
		t.Fatalf("receipt get status = %d, body=%s", response.Code, response.Body.String())
	}

	response, request = makeRequest(http.MethodPost, "/projects/project-1/tenants/tenant-1/mutation-receipts/search", `{"pageNumber":1,"rowSize":10}`)
	controller.SearchReceipts(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("receipt search status = %d, body=%s", response.Code, response.Body.String())
	}
	if service.projectWrites != 1 || service.projectSearches != 1 || service.receiptWrites != 1 || service.receiptGets != 1 || service.receiptSearches != 1 {
		t.Fatalf("operations did not all delegate: %+v", service)
	}
}

func TestSearchActivityForwardsPlatformAuditContract(t *testing.T) {
	var decoded auditactivity.SearchRequest
	if err := json.Unmarshal([]byte(`{"requestBody":{"scope":"ME","pageInfo":{"rowSize":20}}}`), &decoded); err != nil {
		t.Fatal(err)
	}
	if _, err := coreannotation.Process(decoded, coreannotation.ValidationRules[auditactivity.SearchRequest]{}); err != nil {
		t.Fatalf("DTO processing failed: %v", err)
	}
	service := &serviceStub{}
	controller := auditcontrollerimpl.New(service)
	request := httptest.NewRequest(http.MethodPost, "/search", strings.NewReader(`{"scope":"ME","pageInfo":{"rowSize":20}}`))
	response := httptest.NewRecorder()

	controller.SearchActivity(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if service.calls != 1 || service.input.RequestBody.Scope != "ME" || service.input.RequestBody.PageInfo.RowSize != 20 {
		t.Fatalf("service received %+v after %d calls", service.input, service.calls)
	}
}
