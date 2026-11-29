package platformregistry

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	core "grovehub/libs/core/gateway"
)

const project = "10000000-0000-4000-8000-000000000001"
const tenantID = "20000000-0000-4000-8000-000000000001"
const otherProject = "10000000-0000-4000-8000-000000000002"

func TestProjectBoundRegistryClient(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil { t.Fatal(err) }
	credentials := core.Ed25519Credentials{Keys: map[string]core.TrustedWorkloadKey{
		"fixture": {PublicKey: public, Issuer: "issuer", Subject: "subject", Scopes: []string{"registry.tenant.read", "registry.tenant.create", "registry.tenant.status"}},
	}}
	behavior := ""
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		claims, err := credentials.VerifyCredential(r.Context(), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if err != nil || claims.TargetProjectID != project || claims.Audience != "platform" || claims.RequestMethod != r.Method || claims.RequestURI != r.URL.RequestURI() || len(claims.Scopes) != 1 || r.Header.Get("Cookie") != "" {
			t.Error("invalid signed request")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		code, version, generation, status := 200, 1, 1, "ACTIVE"
		wantScope, wantLevel, wantTenant := "registry.tenant.read", "TENANT", tenantID
		switch r.Method {
		case http.MethodPost:
			code, status = 201, "DISABLED"
			wantScope, wantLevel, wantTenant = "registry.tenant.create", "PROJECT", ""
		case http.MethodPatch:
			version, generation, status = 2, 2, "DISABLED"
			wantScope = "registry.tenant.status"
		}
		if claims.Scopes[0] != wantScope || claims.TargetScope != wantLevel || claims.TargetTenantID != wantTenant {
			t.Error("incorrect signed target")
		}
		if behavior == "active-replay" && r.Method == http.MethodPost { status, version = "ACTIVE", 2 }
		if behavior == "denied" { w.WriteHeader(403); return }
		if behavior == "conflict" { w.WriteHeader(409); return }
		if behavior == "oversize" { _, _ = w.Write([]byte(strings.Repeat("x", responseLimit+1))); return }
		p := project
		if behavior == "wrong-owner" { p = otherProject }
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{"success":true,"data":map[string]any{
			"projectId":p,"tenantId":tenantID,"externalReference":"school-a","status":status,"version":version,"sessionGeneration":generation,
			"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z",
		}})
	}))
	defer server.Close()
	cfg := Config{Origin:server.URL, ProjectID:project, Audience:"platform", Issuer:"issuer", Subject:"subject", KeyID:"fixture", PrivateKey:base64.RawURLEncoding.EncodeToString(private)}
	client, err := New(cfg)
	if err != nil { t.Fatal(err) }
	ctx := context.Background()
	if value, err := client.Get(ctx, tenantID); err != nil || value.ProjectId != project { t.Fatal("get failed", err) }
	if value, err := client.Create(ctx, "school-a"); err != nil || string(value.Status) != "DISABLED" { t.Fatal("create failed", err) }
	if value, err := client.ChangeStatus(ctx, tenantID, 1, "DISABLED"); err != nil || value.SessionGeneration != 2 { t.Fatal("status failed", err) }
	behavior = "active-replay"
	if value, err := client.Create(ctx, "school-a"); err != nil || value.TenantId != tenantID || string(value.Status) != "ACTIVE" || value.Version != 2 { t.Fatal("provisioning replay failed", err) }
	behavior = ""
	for _, tc := range []struct { mode string; want error }{{"wrong-owner",ErrUnavailable},{"oversize",ErrUnavailable},{"denied",ErrDenied},{"conflict",ErrConflict}} {
		behavior = tc.mode
		if _, err := client.Get(ctx, tenantID); !errors.Is(err,tc.want) { t.Errorf("%s: got %v",tc.mode,err) }
	}
	before := calls
	if _, err := client.Get(ctx,"../bad"); !errors.Is(err,ErrDenied) || before != calls { t.Fatal("invalid identifier dispatched") }
	cfg.Origin = "http://example.test"
	if _, err := New(cfg); !errors.Is(err,ErrDenied) { t.Fatal("insecure origin accepted") }
}

func TestRoutePolicy(t *testing.T) {
	prefix := "/registry/restricted/projects/"+project+"/tenants"
	for _, tc := range []struct{method,path string}{
		{"GET",prefix+"/"+tenantID+"?x=1"},
		{"GET","/registry/restricted/projects/"+otherProject+"/tenants/"+tenantID},
		{"GET",prefix+"/"+tenantID+"/status"},
		{"GET",prefix+"/not-a-uuid"},
		{"POST","/registry/restricted/workloads"},
	} {
		if _, err := policy(project,httptest.NewRequest(tc.method,tc.path,nil)); !errors.Is(err,ErrDenied) { t.Errorf("accepted %s %s",tc.method,tc.path) }
	}
}
