package restricted_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"grovehub/services/integration/client/mail"
	controller "grovehub/services/integration/internal/app/controller/mail/restricted/impl"
	"grovehub/services/integration/internal/app/routes"
)

func TestReconciliationRejectsAnonymousRequests(t *testing.T) {
	mux := http.NewServeMux()
	routes.RegisterMailReconciliationHTTP(mux, controller.New(nil))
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
