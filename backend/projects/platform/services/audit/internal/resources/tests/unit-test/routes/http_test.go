package routes_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	activitycontroller "grovehub/services/audit/internal/app/controller/activity/restricted/impl"
	projectcontroller "grovehub/services/audit/internal/app/controller/projectactivity/restricted/impl"
	receiptcontroller "grovehub/services/audit/internal/app/controller/receipt/restricted/impl"
	"grovehub/services/audit/internal/app/routes"
)

func TestGeneratedRestrictedRoutes(t *testing.T) {
	mux := http.NewServeMux()
	for _, route := range routes.PlatformRoutes(routes.Controllers{
		Activity:        activitycontroller.New(nil),
		ProjectActivity: projectcontroller.New(nil, nil),
		Receipt:         receiptcontroller.New(nil, nil),
	}) {
		mux.Handle(route.Method+" "+route.Pattern, route.Handler)
	}

	for _, pattern := range []string{
		"POST /audit/restricted/projects/{projectId}/activities",
		"POST /audit/restricted/projects/{projectId}/activities/search",
		"POST /audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts",
		"GET /audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts/{executionId}",
		"POST /audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts/search",
	} {
		method, path, _ := strings.Cut(pattern, " ")
		path = strings.NewReplacer("{projectId}", "e93696cc-15f0-4e06-9577-0d5cfc2a83c8", "{tenantId}", "e93696cc-15f0-4e06-9577-0d5cfc2a83c9", "{executionId}", "e93696cc-15f0-4e06-9577-0d5cfc2a83ca").Replace(path)
		t.Run(pattern, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(method, path, nil))
			if w.Code != http.StatusForbidden || w.Body.Len() != 0 {
				t.Fatalf("route missing or unauthenticated access permitted: status=%d", w.Code)
			}
		})
	}
}
