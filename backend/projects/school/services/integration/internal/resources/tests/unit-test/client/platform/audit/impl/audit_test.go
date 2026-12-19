package impl

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	platformauditimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/audit/impl"
	coreerrors "grovehub/libs/core/errors"
	headercontext "grovehub/libs/core/headercontext"
	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

func TestAuditClientPostsAndFetchesAllPublishedContracts(t *testing.T) {
	wantPaths := map[string]bool{
		"POST /audit/restricted/search":                                                           false,
		"POST /audit/restricted/projects/project-1/activities":                                    false,
		"POST /audit/restricted/projects/project-1/activities/search":                             false,
		"POST /audit/restricted/projects/project-1/tenants/tenant-1/mutation-receipts":            false,
		"GET /audit/restricted/projects/project-1/tenants/tenant-1/mutation-receipts/execution-1": false,
		"POST /audit/restricted/projects/project-1/tenants/tenant-1/mutation-receipts/search":     false,
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		key := request.Method + " " + request.URL.Path
		if _, exists := wantPaths[key]; !exists {
			t.Errorf("unexpected request %s", key)
		}
		wantPaths[key] = true
		if request.Header.Get("X-Correlation-ID") != "correlation-1" || request.Header.Get("X-Request-ID") != "request-1" {
			t.Errorf("request metadata not forwarded: %v", request.Header)
		}
		if request.Method == http.MethodPost {
			if request.Header.Get("Content-Type") != "application/json" {
				t.Errorf("content type = %q", request.Header.Get("Content-Type"))
			}
			var body map[string]any
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
			}
		}
		if key == "POST /audit/restricted/projects/project-1/activities" || key == "POST /audit/restricted/projects/project-1/tenants/tenant-1/mutation-receipts" {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer server.Close()

	client, err := platformauditimpl.New(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx := headercontext.WithValues(context.Background(), headercontext.Values{CorrelationID: "correlation-1", RequestID: "request-1"})
	project := "project-1"
	tenant := "tenant-1"
	execution := "execution-1"
	operations := []struct {
		name string
		run  func() error
	}{
		{"activity search", func() error {
			_, err := client.SearchActivity(ctx, auditactivity.SearchRequest{RequestBody: auditactivity.Search{Scope: "ME"}})
			return err
		}},
		{"project activity write", func() error {
			_, err := client.WriteProjectActivity(ctx, auditproject.WriteRequest{Params: auditproject.Params{ProjectID: project}, RequestBody: auditproject.Input{EventID: "event-1"}})
			return err
		}},
		{"project activity search", func() error {
			_, err := client.SearchProjectActivities(ctx, auditproject.SearchRequest{Params: auditproject.Params{ProjectID: project}, RequestBody: auditproject.SearchInput{PageNumber: 1, RowSize: 10}})
			return err
		}},
		{"receipt write", func() error {
			_, err := client.WriteReceipt(ctx, auditreceipt.WriteRequest{Params: auditreceipt.Params{ProjectID: project, TenantID: tenant}, RequestBody: auditreceipt.Input{ExecutionID: execution}})
			return err
		}},
		{"receipt get", func() error {
			_, err := client.GetReceipt(ctx, auditreceipt.GetRequest{Params: auditreceipt.GetParams{ProjectID: project, TenantID: tenant, ExecutionID: execution}})
			return err
		}},
		{"receipt search", func() error {
			_, err := client.SearchReceipts(ctx, auditreceipt.SearchRequest{Params: auditreceipt.Params{ProjectID: project, TenantID: tenant}, RequestBody: auditreceipt.SearchInput{PageNumber: 1, RowSize: 10}})
			return err
		}},
	}
	for _, operation := range operations {
		t.Run(operation.name, func(t *testing.T) {
			if err := operation.run(); err != nil {
				t.Fatal(err)
			}
		})
	}
	for path, called := range wantPaths {
		if !called {
			t.Errorf("request %s was not made", path)
		}
	}
}

func TestAuditClientPreservesPlatformErrorIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusForbidden)
		_, _ = writer.Write([]byte(`{"success":false,"errorCode":"AUDIT_FORBIDDEN","errorMessage":"Access denied","httpErrorCode":403,"errorMetaData":{}}`))
	}))
	defer server.Close()
	client, err := platformauditimpl.New(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.SearchActivity(context.Background(), auditactivity.SearchRequest{})
	var applicationError *coreerrors.Error
	if !errors.As(err, &applicationError) || applicationError.Definition().Code() != "AUDIT_FORBIDDEN" {
		t.Fatalf("error identity was lost: %v", err)
	}
}
