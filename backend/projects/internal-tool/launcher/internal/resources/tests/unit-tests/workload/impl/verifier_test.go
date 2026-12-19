package impl

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"testing"
	"time"

	workload "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher/internal/src/workload/impl"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

func TestVerifierUsesGeneratedRouteCapabilities(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	credentials := coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
		"caller-key": {PublicKey: publicKey, Issuer: "caller", Subject: "caller-service", Scopes: []string{"identity.accounts.get"}, AllowDelegation: true},
	}}
	verifier := workload.New(credentials, "internal-tool")
	routes := platformbootstrap.Routes{{
		Method: "GET", Pattern: "GET /restricted/identity/accounts/{accountId}",
		Policy: platformbootstrap.RoutePolicy{Capability: "identity.accounts.get", RequireWorkload: true, RequireActor: true},
	}}
	if err := verifier.SetRoutes(routes); err != nil {
		t.Fatal(err)
	}
	token, err := coregateway.SignWorkload("caller-key", "caller", privateKey, coregateway.WorkloadClaims{
		Subject: "caller-service", Audience: "internal-tool", ExpiresAt: time.Now().Add(time.Minute),
		Scopes: []string{"identity.accounts.get"}, TenantID: "tenant-1", ActorGID: "person-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://internal-tool/restricted/identity/accounts/account-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Pattern = "GET /restricted/identity/accounts/{accountId}"
	request.Header.Set("Authorization", "Bearer "+token)
	if _, err := verifier.VerifyWorkload(request.Context(), request); err != nil {
		t.Fatalf("configured route was not authorized: %v", err)
	}

	request.Pattern = "POST /restricted/identity/accounts"
	if _, err := verifier.VerifyWorkload(request.Context(), request); err == nil {
		t.Fatal("unconfigured route was authorized")
	}
}
