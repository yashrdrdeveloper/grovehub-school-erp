package bootstrap_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gorm.io/gorm"

	"grovehub/services/registry"
)

func TestRegistryRuntimeRejectsInvalidDependencies(t *testing.T) {
	for _, input := range []registry.Dependencies{
		{},
		{DB: &gorm.DB{}},
		{DB: &gorm.DB{}, Audience: " deployment "},
		{Audience: "deployment"},
	} {
		if runtime, err := registry.Bootstrap().Build(input); err == nil || runtime != nil {
			t.Fatal("invalid dependencies accepted")
		}
	}
}

func TestRegistryRoutesRequireCredentials(t *testing.T) {
	// A zero-value DB ensures that missing credentials must be rejected
	// without accessing the database.
	runtime, err := registry.Bootstrap().Build(registry.Dependencies{
		DB: &gorm.DB{}, Audience: "test-deployment",
	})
	if err != nil {
		t.Fatal(err)
	}
	if runtime.Authorization() == nil {
		t.Fatal("missing authorization client")
	}

	mux := http.NewServeMux()
	runtime.RegisterHTTP(mux)

	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/projects/project"},
		{http.MethodPost, "/projects"},
		{http.MethodPatch, "/projects/project/status"},
		{http.MethodGet, "/projects/project/tenants/tenant"},
		{http.MethodPost, "/projects/project/tenants"},
		{http.MethodPatch, "/projects/project/tenants/tenant/status"},
		{http.MethodGet, "/workloads/workload"},
		{http.MethodPost, "/workloads"},
		{http.MethodPatch, "/workloads/workload/status"},
		{http.MethodPost, "/workloads/workload/keys"},
		{http.MethodDelete, "/workloads/workload/keys/key"},
		{http.MethodPost, "/workloads/workload/grants"},
		{http.MethodDelete, "/workloads/workload/grants/grant"},
	} {
		t.Run(route.method+route.path, func(t *testing.T) {
			for _, tier := range []string{"restricted", "public", "protected"} {
				r := httptest.NewRequest(route.method, "/registry/"+tier+route.path, nil)
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, r)

				expected := http.StatusNotFound
				if tier == "restricted" {
					expected = http.StatusForbidden
				}
				if w.Code != expected {
					t.Fatalf("%s: expected %d, got %d", tier, expected, w.Code)
				}
			}
		})
	}
}
