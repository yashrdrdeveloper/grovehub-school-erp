package restricted_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/services/integration/client/mail"
	controller "grovehub/services/integration/internal/app/controller/mail/restricted/impl"
)

func TestReconciliationRejectsAnonymousRequests(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("POST "+mail.ReconciliationPath, http.HandlerFunc(controller.New(nil).Search))
	r := httptest.NewRequest(http.MethodPost, mail.ReconciliationPath, strings.NewReader(`{"tenantId":"school","limit":10}`))
	_, pattern := mux.Handler(r)
	if pattern != "POST "+mail.ReconciliationPath {
		t.Fatalf("unexpected generated route: %q", pattern)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, w.Header())
	}
	for _, path := range []string{"/integrations/public/mail/reconciliation/search", "/integrations/protected/mail/reconciliation/search"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("unexpected alias %s: %d", path, w.Code)
		}
	}
}

func TestReconciliationRequiresRegistryPlatformExecution(t *testing.T) {
	for _, tc := range []struct {
		caller, capability string
		want               int
	}{
		{"", mail.ReconciliationScope, http.StatusServiceUnavailable},
		{"11111111-1111-4111-8111-111111111111", mail.ReconciliationScope, http.StatusForbidden},
		{"", "internal.integration.catalog.read", http.StatusForbidden},
	} {
		r := httptest.NewRequest(http.MethodPost, mail.ReconciliationPath, strings.NewReader(`{"tenantId":"school","limit":10}`))
		ctx, err := scope.WithVerifiedExecution(r.Context(), scope.Execution{
			Target: scope.Target{Level: scope.Platform}, Capability: tc.capability, CallerProjectID: tc.caller,
			PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
		})
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		controller.New(nil).Search(w, r.WithContext(ctx))
		if w.Code != tc.want {
			t.Fatalf("got %d want %d", w.Code, tc.want)
		}
	}
}
