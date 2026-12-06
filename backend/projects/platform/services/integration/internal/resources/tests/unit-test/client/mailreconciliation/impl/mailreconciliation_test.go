package impl_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	corehttp "grovehub/libs/core/http"
	"grovehub/services/integration"
	"grovehub/services/integration/client/mail"
	"grovehub/services/integration/client/mailreconciliation"
	mailcontroller "grovehub/services/integration/internal/app/controller/mail/restricted/impl"
)

func TestGeneratedReconciliationClient(t *testing.T) {
	input := mailreconciliation.SearchRequest{RequestBody: mail.SearchRequest{TenantID: "school", Limit: 10}}
	called := false
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Method != http.MethodPost || r.URL.RequestURI() != mail.ReconciliationPath {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var body mail.SearchRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body != input.RequestBody {
			t.Errorf("unexpected body: %+v, %v", body, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = corehttp.WriteSuccess(w, http.StatusOK, mail.Report{TenantID: body.TenantID, Receipts: []mail.Receipt{}})
	})
	report, err := integration.NewMailReconciliationHTTPClient(handler).Search(context.Background(), input)
	if !called || err != nil || report.TenantID != "school" {
		t.Fatalf("unexpected response: %+v, %v", report, err)
	}
}

func TestGeneratedReconciliationClientCannotBypassAuthorization(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("POST "+mail.ReconciliationPath, http.HandlerFunc(mailcontroller.New(nil).Search))
	_, err := integration.NewMailReconciliationHTTPClient(mux).Search(context.Background(), mailreconciliation.SearchRequest{RequestBody: mail.SearchRequest{TenantID: "school", Limit: 10}})
	if err == nil {
		t.Fatal("anonymous generated client accepted")
	}
}
