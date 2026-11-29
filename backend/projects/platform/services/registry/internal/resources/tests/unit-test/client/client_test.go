package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/services/registry"
	"grovehub/services/registry/client/authorization"
	"grovehub/services/registry/client/project"
	"grovehub/services/registry/client/tenant"
	"grovehub/services/registry/client/workload"
)

func TestGeneratedClientsUseExactRoutes(t *testing.T) {
	ctx := context.Background()
	var method, uri string
	destination := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method || r.URL.RequestURI() != uri {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
		}
		if r.Header.Get("Authorization") != "Bearer signed-token" {
			t.Fatal("missing workload credential")
		}
		if r.Method == http.MethodDelete || uri == "/registry/restricted/workloads/w/keys" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]string{"projectId": "p", "tenantId": "t", "workloadId": "w", "grantId": "g"},
		})
	})
	handler := authorization.AuthenticatedHandler(destination, func(_ context.Context, m, u string) (string, error) {
		if m != method || u != uri {
			t.Fatalf("credential bound to wrong route: %s %s", m, u)
		}
		return "signed-token", nil
	})
	projects := registry.NewProjectClient(handler)
	tenants := registry.NewTenantClient(handler)
	workloads := registry.NewWorkloadClient(handler)

	method, uri = "GET", "/registry/restricted/projects/p"
	p, err := projects.Get(ctx, project.GetRequest{Params: project.Params{ProjectID: "p"}})
	if err != nil || p.ProjectID != "p" {
		t.Fatalf("project response: %+v, %v", p, err)
	}

	method, uri = "POST", "/registry/restricted/projects"
	if _, err := projects.Create(ctx, project.CreateRequest{}); err != nil {
		t.Fatal(err)
	}
	method, uri = "PATCH", "/registry/restricted/projects/p/status"
	if _, err := projects.ChangeStatus(ctx, project.StatusRequest{Params: project.Params{ProjectID: "p"}}); err != nil {
		t.Fatal(err)
	}

	method, uri = "GET", "/registry/restricted/projects/p/tenants/t"
	tnt, err := tenants.Get(ctx, tenant.GetRequest{Params: tenant.Params{ProjectID: "p", TenantID: "t"}})
	if err != nil || tnt.TenantID != "t" {
		t.Fatalf("tenant response: %+v, %v", tnt, err)
	}
	method, uri = "POST", "/registry/restricted/projects/p/tenants"
	if _, err := tenants.Create(ctx, tenant.CreateRequest{Params: tenant.ProjectParams{ProjectID: "p"}}); err != nil {
		t.Fatal(err)
	}
	method, uri = "PATCH", "/registry/restricted/projects/p/tenants/t/status"
	if _, err := tenants.ChangeStatus(ctx, tenant.StatusRequest{Params: tenant.Params{ProjectID: "p", TenantID: "t"}}); err != nil {
		t.Fatal(err)
	}

	method, uri = "GET", "/registry/restricted/workloads/w"
	wl, err := workloads.Get(ctx, workload.GetRequest{Params: workload.Params{WorkloadID: "w"}})
	if err != nil || wl.WorkloadID != "w" {
		t.Fatalf("workload response: %+v, %v", wl, err)
	}
	method, uri = "POST", "/registry/restricted/workloads"
	if _, err := workloads.Create(ctx, workload.CreateRequest{}); err != nil {
		t.Fatal(err)
	}
	method, uri = "PATCH", "/registry/restricted/workloads/w/status"
	if _, err := workloads.ChangeStatus(ctx, workload.StatusRequest{Params: workload.Params{WorkloadID: "w"}}); err != nil {
		t.Fatal(err)
	}
	method, uri = "POST", "/registry/restricted/workloads/w/keys"
	if _, err := workloads.RegisterKey(ctx, workload.KeyRequest{Params: workload.Params{WorkloadID: "w"}}); err != nil {
		t.Fatal(err)
	}
	method, uri = "DELETE", "/registry/restricted/workloads/w/keys/k"
	if _, err := workloads.RevokeKey(ctx, workload.RevokeKeyRequest{Params: workload.KeyParams{WorkloadID: "w", KeyID: "k"}}); err != nil {
		t.Fatal(err)
	}
	method, uri = "POST", "/registry/restricted/workloads/w/grants"
	grant, err := workloads.CreateGrant(ctx, workload.GrantRequest{Params: workload.Params{WorkloadID: "w"}})
	if err != nil || grant.GrantID != "g" {
		t.Fatalf("grant response: %+v, %v", grant, err)
	}
	method, uri = "DELETE", "/registry/restricted/workloads/w/grants/g"
	if _, err := workloads.RevokeGrant(ctx, workload.RevokeGrantRequest{Params: workload.GrantParams{WorkloadID: "w", GrantID: "g"}}); err != nil {
		t.Fatal(err)
	}
}

func TestAuthenticatedHandlerDoesNotForwardCallerCredentials(t *testing.T) {
	handler := authorization.AuthenticatedHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("X-GH-Identity-Proof") != "" || r.Header.Get("Authorization") != "Bearer new-token" {
			t.Fatal("caller credentials forwarded")
		}
		if r.Header.Get("Idempotency-Key") != "request-key" {
			t.Fatal("missing idempotency key")
		}
		w.WriteHeader(http.StatusNoContent)
	}), func(_ context.Context, method, uri string) (string, error) {
		return "new-token", nil
	})
	r := httptest.NewRequest(http.MethodPost, "/registry/restricted/projects", nil)
	r.Header.Set("Cookie", "session=old")
	r.Header.Set("X-GH-Identity-Proof", "old-proof")
	r.Header.Set("Authorization", "Bearer old-token")
	r.Header.Set("Idempotency-Key", "request-key")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusNoContent || r.Header.Get("Authorization") != "Bearer old-token" {
		t.Fatal("unexpected response or original request mutation")
	}
}

func TestAuthenticatedHandlerFailsClosed(t *testing.T) {
	for _, source := range []authorization.TokenSource{
		nil,
		func(context.Context, string, string) (string, error) { return "", errors.New("signing failed") },
		func(context.Context, string, string) (string, error) { return "bad token", nil },
		func(context.Context, string, string) (string, error) { return "", nil },
	} {
		handler := authorization.AuthenticatedHandler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("invalid credential reached destination")
		}), source)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/registry/restricted/projects/p", nil))
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected forbidden, got %d", w.Code)
		}
	}
}
