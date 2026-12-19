package impl

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	auditadapterimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/audit/impl"
	platformhelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/helpers"
	coregateway "grovehub/libs/core/gateway"
	auditactivity "grovehub/services/audit/client/activity/dto"
	auditproject "grovehub/services/audit/client/projectactivity/dto"
	auditreceipt "grovehub/services/audit/client/receipt/dto"
)

func TestRemoteAdapterSignsAllAuditCapabilitiesAndTargets(t *testing.T) {
	callerPublic, callerPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	platformPublic, platformPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	capabilities := []string{
		"audit.search",
		"audit.project-activity.write",
		"audit.project-activity.read",
		"audit.receipt.write",
		"audit.receipt.read",
	}
	want := map[string]coregateway.WorkloadClaims{
		"POST /audit/restricted/search":                                                           {Scopes: []string{"audit.search"}, TargetScope: "TENANT", TargetTenantID: "tenant-1"},
		"POST /audit/restricted/projects/project-1/activities":                                    {Scopes: []string{"audit.project-activity.write"}, TargetScope: "PROJECT", TargetProjectID: "project-1"},
		"POST /audit/restricted/projects/project-1/activities/search":                             {Scopes: []string{"audit.project-activity.read"}, TargetScope: "PROJECT", TargetProjectID: "project-1"},
		"POST /audit/restricted/projects/project-1/tenants/tenant-1/mutation-receipts":            {Scopes: []string{"audit.receipt.write"}, TargetScope: "TENANT", TargetProjectID: "project-1", TargetTenantID: "tenant-1"},
		"GET /audit/restricted/projects/project-1/tenants/tenant-1/mutation-receipts/execution-1": {Scopes: []string{"audit.receipt.read"}, TargetScope: "TENANT", TargetProjectID: "project-1", TargetTenantID: "tenant-1"},
		"POST /audit/restricted/projects/project-1/tenants/tenant-1/mutation-receipts/search":     {Scopes: []string{"audit.receipt.read"}, TargetScope: "TENANT", TargetProjectID: "project-1", TargetTenantID: "tenant-1"},
	}
	credentials := coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
		"school-platform": {PublicKey: platformPublic, Issuer: "school", Subject: "school-integration", Scopes: capabilities, AllowDelegation: true},
	}}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		key := request.Method + " " + request.URL.RequestURI()
		expected, exists := want[key]
		if !exists {
			t.Errorf("unexpected Platform request %s", key)
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		authorization := request.Header.Get("Authorization")
		if len(authorization) < len("Bearer ") || authorization[:len("Bearer ")] != "Bearer " {
			t.Errorf("missing signed Platform workload: %q", authorization)
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		claims, verifyErr := credentials.VerifyCredential(request.Context(), authorization[len("Bearer "):])
		if verifyErr != nil || claims.RequestMethod != request.Method || claims.RequestURI != request.URL.RequestURI() || claims.TargetScope != expected.TargetScope || claims.TargetProjectID != expected.TargetProjectID || claims.TargetTenantID != expected.TargetTenantID || claims.TenantID != "tenant-1" || claims.ActorGID != "actor-1" || len(claims.Scopes) != 1 || claims.Scopes[0] != expected.Scopes[0] {
			t.Errorf("wrong delegated claims for %s: claims=%+v error=%v", key, claims, verifyErr)
		}
		if request.Method == http.MethodPost && (request.URL.Path == "/audit/restricted/projects/project-1/activities" || request.URL.Path == "/audit/restricted/projects/project-1/tenants/tenant-1/mutation-receipts") {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer server.Close()

	callerToken, err := coregateway.SignWorkload("school-caller", "school", callerPrivate, coregateway.WorkloadClaims{
		Subject: "school-caller", Audience: "school", ExpiresAt: time.Now().Add(time.Minute), Scopes: capabilities,
		TenantID: "tenant-1", ActorGID: "actor-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	incoming := httptest.NewRequest(http.MethodPost, "/restricted/integration/audit/search", nil)
	incoming.Pattern = "POST /restricted/integration/audit/search"
	incoming.Header.Set("Authorization", "Bearer "+callerToken)
	incomingVerifier := coregateway.ScopedWorkloadVerifier{
		Credentials: coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
			"school-caller": {PublicKey: callerPublic, Issuer: "school", Subject: "school-caller", Scopes: capabilities, AllowDelegation: true},
		}},
		Audience: "school",
		Routes:   map[string]coregateway.RoutePolicy{incoming.Pattern: {Scope: "audit.search", RequireActor: true}},
	}
	ctx, err := incomingVerifier.VerifyWorkload(incoming.Context(), incoming)
	if err != nil {
		t.Fatal(err)
	}

	adapter, err := auditadapterimpl.NewRemote(platformhelpers.WorkloadConfig{
		Origin: server.URL, ProjectID: "project-1", KeyID: "school-platform", Issuer: "school", Subject: "school-integration",
		Audience: "platform", PrivateKey: platformPrivate,
	})
	if err != nil {
		t.Fatal(err)
	}
	project, tenant, execution := "project-1", "tenant-1", "execution-1"
	operations := []func() error{
		func() error { _, err := adapter.SearchActivity(ctx, auditactivity.SearchRequest{}); return err },
		func() error {
			_, err := adapter.WriteProjectActivity(ctx, auditproject.WriteRequest{Params: auditproject.Params{ProjectID: project}})
			return err
		},
		func() error {
			_, err := adapter.SearchProjectActivities(ctx, auditproject.SearchRequest{Params: auditproject.Params{ProjectID: project}})
			return err
		},
		func() error {
			_, err := adapter.WriteReceipt(ctx, auditreceipt.WriteRequest{Params: auditreceipt.Params{ProjectID: project, TenantID: tenant}})
			return err
		},
		func() error {
			_, err := adapter.GetReceipt(ctx, auditreceipt.GetRequest{Params: auditreceipt.GetParams{ProjectID: project, TenantID: tenant, ExecutionID: execution}})
			return err
		},
		func() error {
			_, err := adapter.SearchReceipts(ctx, auditreceipt.SearchRequest{Params: auditreceipt.Params{ProjectID: project, TenantID: tenant}})
			return err
		},
	}
	for index, operation := range operations {
		if err := operation(); err != nil {
			t.Fatalf("operation %d failed: %v", index, err)
		}
	}
	if _, err := adapter.SearchProjectActivities(ctx, auditproject.SearchRequest{Params: auditproject.Params{ProjectID: "another-project"}}); !errors.Is(err, coregateway.ErrWorkloadDenied) {
		t.Fatalf("cross-project access error = %v, want %v", err, coregateway.ErrWorkloadDenied)
	}
}
