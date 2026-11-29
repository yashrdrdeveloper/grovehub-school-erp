package owned_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/owned"
)

func TestOwnedRestrictedDispatch(t *testing.T) {
	shared := http.NewServeMux()
	owner := http.NewServeMux()
	const route = "GET /registry/restricted/projects/{projectId}"

	shared.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
		t.Error("shared handler must not be called directly")
	})
	owner.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("projectId") != "example" {
			t.Error("missing route parameter")
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	legacy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	handler := owned.New(shared, owner, legacy)

	for _, test := range []struct {
		name, method, path, header, value string
		status                            int
	}{
		{"owned route", "GET", "/registry/restricted/projects/example", "Authorization", "Bearer test-token", 204},
		{"owner still authenticates", "GET", "/registry/restricted/projects/example", "", "", 403},
		{"cookie rejected", "GET", "/registry/restricted/projects/example", "Cookie", "session=example", 403},
		{"identity proof rejected", "GET", "/registry/restricted/projects/example", "X-GH-Identity-Proof", "proof", 403},
		{"unknown path", "GET", "/registry/restricted/missing", "", "", 401},
		{"wrong method", "POST", "/registry/restricted/projects/example", "", "", 401},
		{"implicit HEAD", "HEAD", "/registry/restricted/projects/example", "", "", 401},
		{"legacy route", "GET", "/identity/restricted/accounts", "", "", 401},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest(test.method, test.path, nil)
			if test.header != "" {
				r.Header.Set(test.header, test.value)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != test.status {
				t.Fatalf("expected %d, got %d", test.status, w.Code)
			}
		})
	}
}

func TestOwnedRestrictedDispatchRejectsUnsharedRegistration(t *testing.T) {
	shared := http.NewServeMux()
	owner := http.NewServeMux()
	owner.HandleFunc("GET /registry/restricted/projects/{id}", func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("unshared route reached owner")
	})

	w := httptest.NewRecorder()
	owned.New(shared, owner, nil).ServeHTTP(w, httptest.NewRequest("GET", "/registry/restricted/projects/example", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected forbidden, got %d", w.Code)
	}
}

func TestMissingDispatchDependencies(t *testing.T) {
	mux := http.NewServeMux()
	for _, handler := range []http.Handler{
		owned.New(nil, mux, nil),
		owned.New(mux, nil, nil),
		owned.New(mux, mux, nil),
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/unknown", nil))
		if w.Code != http.StatusForbidden {
			t.Fatalf("missing dependency allowed request: %d", w.Code)
		}
	}
}
