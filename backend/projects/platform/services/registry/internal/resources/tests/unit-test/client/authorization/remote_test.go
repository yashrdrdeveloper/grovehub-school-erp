package authorization_test

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/services/registry"
	"grovehub/services/registry/client/authorization"
	"grovehub/services/registry/client/project"
)

func TestRemoteRegistryCredentials(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	const p = "018e1234-1234-7123-8123-123456789abc"
	const n = "018e1234-1234-7123-8123-123456789abd"
	const w = "018e1234-1234-7123-8123-123456789abe"
	const g = "018e1234-1234-7123-8123-123456789abf"
	const prefix = "/registry/restricted"
	cases := []struct {
		method, path, capability, level, projectID, tenantID string
	}{
		{"GET", "/projects/" + p, "registry.project.read", "PROJECT", p, ""},
		{"POST", "/projects", "registry.project.create", "PLATFORM", "", ""},
		{"PATCH", "/projects/" + p + "/status", "registry.project.status", "PROJECT", p, ""},
		{"GET", "/projects/" + p + "/tenants/" + n, "registry.tenant.read", "TENANT", p, n},
		{"POST", "/projects/" + p + "/tenants", "registry.tenant.create", "PROJECT", p, ""},
		{"PATCH", "/projects/" + p + "/tenants/" + n + "/status", "registry.tenant.status", "TENANT", p, n},
		{"GET", "/workloads/" + w, "registry.workload.read", "PLATFORM", "", ""},
		{"POST", "/workloads", "registry.workload.create", "PLATFORM", "", ""},
		{"PATCH", "/workloads/" + w + "/status", "registry.workload.status", "PLATFORM", "", ""},
		{"POST", "/workloads/" + w + "/keys", "registry.key.register", "PLATFORM", "", ""},
		{"DELETE", "/workloads/" + w + "/keys/key-1", "registry.key.revoke", "PLATFORM", "", ""},
		{"POST", "/workloads/" + w + "/grants", "registry.grant.create", "PLATFORM", "", ""},
		{"DELETE", "/workloads/" + w + "/grants/" + g, "registry.grant.revoke", "PLATFORM", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			verifier := coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
				"key-1": {PublicKey: publicKey, Issuer: "operator", Subject: "test", Scopes: []string{tc.capability}},
			}}
			server := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
				token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				claims, err := verifier.VerifyCredential(r.Context(), token)
				if err != nil || claims.Audience != "test-platform" || len(claims.Scopes) != 1 ||
					claims.Scopes[0] != tc.capability || claims.TargetScope != tc.level ||
					claims.TargetProjectID != tc.projectID || claims.TargetTenantID != tc.tenantID ||
					claims.RequestMethod != tc.method || claims.RequestURI != prefix+tc.path ||
					r.Method != tc.method || r.URL.RequestURI() != prefix+tc.path ||
					r.Header.Get("Cookie") != "" || r.Header.Get("X-GH-Identity-Proof") != "" {
					t.Errorf("invalid signed request: %+v, %v", claims, err)
					out.WriteHeader(http.StatusForbidden)
					return
				}
				out.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()
			handler, err := authorization.NewRemoteHandler(authorization.RemoteConfig{
				Origin: server.URL, Audience: "test-platform", Issuer: "operator",
				Subject: "test", KeyID: "key-1", PrivateKey: privateKey,
			})
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(tc.method, prefix+tc.path, nil)
			r.Header.Set("Cookie", "session=old")
			r.Header.Set("Authorization", "Bearer old")
			r.Header.Set("X-GH-Identity-Proof", "old")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, r)
			if recorder.Code != http.StatusNoContent {
				t.Fatalf("unexpected status %d", recorder.Code)
			}
		})
	}
}

func TestRemoteRegistryRejectsUnknownOperations(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid operation reached network")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	handler, err := authorization.NewRemoteHandler(authorization.RemoteConfig{
		Origin: server.URL, Audience: "test-platform", Issuer: "operator",
		Subject: "test", KeyID: "key-1", PrivateKey: privateKey,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/identity/restricted/accounts",
		"/registry/public/projects",
		"/registry/restricted/projects",
		"/registry/restricted/projects/bad-id",
		"/registry/restricted/projects/018e1234-1234-7123-8123-123456789abc?extra=1",
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code < 400 {
			t.Errorf("unexpected status %d for %s", w.Code, path)
		}
	}
}

func TestGeneratedProjectClientOverNetwork(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	const id = "018e1234-1234-7123-8123-123456789abc"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"success\":true,\"data\":{\"projectId\":\"" + id + "\"}}"))
	}))
	defer server.Close()
	handler, err := authorization.NewRemoteHandler(authorization.RemoteConfig{
		Origin: server.URL, Audience: "test-platform", Issuer: "operator",
		Subject: "test", KeyID: "key-1", PrivateKey: privateKey,
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := registry.NewProjectClient(handler).Get(context.Background(), project.GetRequest{
		Params: project.Params{ProjectID: id},
	})
	if err != nil || result.ProjectID != id {
		t.Fatalf("unexpected project: %+v, %v", result, err)
	}
}
