package impl

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	platformhelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/adapters/platform/helpers"
	identityimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/adapters/platform/identity/impl"
	coregateway "grovehub/libs/core/gateway"
	projectcatalog "grovehub/services/identity/client/projectcatalog/dto"
)

func TestIdentityAdapterDelegatesOnlyToConfiguredSchoolProject(t *testing.T) {
	callerPublic, callerPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	platformPublic, platformPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	platformKeys := coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
		"internal-tool-identity": {PublicKey: platformPublic, Issuer: "internal-tool", Subject: "internal-tool-integration", Scopes: []string{"identity.capabilities.register"}, AllowDelegation: true},
	}}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		authorization := request.Header.Get("Authorization")
		if !strings.HasPrefix(authorization, "Bearer ") {
			t.Fatal("signed Platform credential missing")
		}
		claims, verifyErr := platformKeys.VerifyCredential(request.Context(), strings.TrimPrefix(authorization, "Bearer "))
		if verifyErr != nil || claims.TargetScope != "PROJECT" || claims.TargetProjectID != "internal-tool-project" || len(claims.Scopes) != 1 || claims.Scopes[0] != "identity.capabilities.register" {
			t.Fatalf("delegated claims = %+v, error = %v", claims, verifyErr)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer server.Close()

	credential, err := coregateway.SignWorkload("internal-tool-caller", "internal-tool", callerPrivate, coregateway.WorkloadClaims{
		Subject: "internal-tool-caller", Audience: "internal-tool", ExpiresAt: time.Now().Add(time.Minute), Scopes: []string{"identity.capabilities.register"},
	})
	if err != nil {
		t.Fatal(err)
	}
	incoming := httptest.NewRequest(http.MethodPost, "/restricted/integration/identity/capabilities/register", nil)
	incoming.Pattern = "POST /restricted/integration/identity/capabilities/register"
	incoming.Header.Set("Authorization", "Bearer "+credential)
	verifier := coregateway.ScopedWorkloadVerifier{
		Credentials: coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
			"internal-tool-caller": {PublicKey: callerPublic, Issuer: "internal-tool", Subject: "internal-tool-caller", Scopes: []string{"identity.capabilities.register"}, AllowDelegation: true},
		}},
		Audience: "internal-tool",
		Routes:   map[string]coregateway.RoutePolicy{incoming.Pattern: {Scope: "identity.capabilities.register"}},
	}
	ctx, err := verifier.VerifyWorkload(incoming.Context(), incoming)
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := identityimpl.NewRemote(platformhelpers.WorkloadConfig{
		Origin: server.URL, ProjectID: "internal-tool-project", KeyID: "internal-tool-identity", Issuer: "internal-tool", Subject: "internal-tool-integration",
		Audience: "platform", PrivateKey: platformPrivate,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.RegisterCapabilities(ctx, projectcatalog.Request{}); err != nil {
		t.Fatal(err)
	}
}
