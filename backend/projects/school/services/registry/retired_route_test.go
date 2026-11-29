package registry_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry"
)

func TestRetiredAccessRouteIsNotRegistered(t *testing.T) {
	mux := http.NewServeMux()
	if err := registry.RegisterHTTP(mux, nil, "", "", ""); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/school/restricted/registry/schools/00000000-0000-4000-8000-000000000001/access-check", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("retired access route returned %d", response.Code)
	}
	if response.Header().Get("X-GH-Session-Generation") != "" {
		t.Fatal("retired access route exposed session generation")
	}
}
