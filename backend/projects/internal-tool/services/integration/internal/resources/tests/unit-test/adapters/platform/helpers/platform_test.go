package helpers

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	platformhelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/adapters/platform/helpers"
	coregateway "grovehub/libs/core/gateway"
)

func TestWorkloadHTTPClientSignsAndForwardsCorrelationHeaders(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		authorization := request.Header.Get("Authorization")
		if len(authorization) <= len("Bearer ") || authorization[:len("Bearer ")] != "Bearer " {
			t.Error("request has no signed workload credential")
		} else {
			claims, verifyErr := (coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
				"internal-tool-test": {PublicKey: publicKey, Issuer: "internal-tool-test", Subject: "internal-tool-integration", Scopes: []string{"identity.capabilities.register"}},
			}}).VerifyCredential(request.Context(), authorization[len("Bearer "):])
			if verifyErr != nil || len(claims.Scopes) != 1 || claims.Scopes[0] != "identity.capabilities.register" {
				t.Errorf("invalid signed claims: %+v, error: %v", claims, verifyErr)
			}
		}
		if request.Header.Get("X-Correlation-ID") != "correlation-1" || request.Header.Get("X-Request-ID") != "request-1" || request.Header.Get("Traceparent") != "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01" {
			t.Errorf("correlation headers not forwarded: %v", request.Header)
		}
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := platformhelpers.NewWorkloadHTTPClient(platformhelpers.WorkloadConfig{
		Origin: server.URL, KeyID: "internal-tool-test", Issuer: "internal-tool-test", Subject: "internal-tool-integration",
		Audience: "platform", PrivateKey: privateKey,
	}, func(*http.Request) (coregateway.WorkloadClaims, error) {
		return coregateway.WorkloadClaims{Scopes: []string{"identity.capabilities.register"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Correlation-ID", "correlation-1")
	request.Header.Set("X-Request-ID", "request-1")
	request.Header.Set("Traceparent", "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01")
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestDelegatedClaimsRequireVerifiedWorkloadContext(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	publicKey := privateKey.Public().(ed25519.PublicKey)
	credential, err := coregateway.SignWorkload("internal-tool-caller", "internal-tool", privateKey, coregateway.WorkloadClaims{
		Subject: "internal-tool-identity", Audience: "internal-tool", ExpiresAt: time.Now().Add(time.Minute),
		Scopes: []string{"identity.capabilities.register"}, TenantID: "tenant-1", ActorGID: "actor-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/restricted/integration/audit/search", nil)
	request.Pattern = "POST /restricted/integration/audit/search"
	request.Header.Set("Authorization", "Bearer "+credential)
	verifier := coregateway.ScopedWorkloadVerifier{
		Credentials: coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
			"internal-tool-caller": {PublicKey: publicKey, Issuer: "internal-tool", Subject: "internal-tool-identity", Scopes: []string{"identity.capabilities.register"}, AllowDelegation: true},
		}},
		Audience: "internal-tool",
		Routes: map[string]coregateway.RoutePolicy{
			request.Pattern: {Scope: "identity.capabilities.register", RequireActor: true},
		},
	}
	verifiedContext, err := verifier.VerifyWorkload(request.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := platformhelpers.DelegatedClaims(verifiedContext, request, "identity.capabilities.register", "TENANT", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if claims.ActorGID != "actor-1" || claims.TenantID != "tenant-1" || claims.TargetTenantID != "tenant-1" || claims.Scopes[0] != "identity.capabilities.register" {
		t.Fatalf("delegated claims = %+v", claims)
	}
	if _, err := platformhelpers.DelegatedClaims(verifiedContext, request, "audit.receipt.read", "TENANT", "project-1", "tenant-1"); err == nil {
		t.Fatal("caller without the requested capability produced delegated claims")
	}
	if _, err := platformhelpers.DelegatedClaims(context.Background(), request, "identity.capabilities.register", "TENANT", "", ""); err == nil {
		t.Fatal("unverified context produced delegated claims")
	}
}
