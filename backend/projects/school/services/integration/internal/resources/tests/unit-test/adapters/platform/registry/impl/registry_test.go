package impl

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	platformhelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/helpers"
	registryimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/registry/impl"
	coregateway "grovehub/libs/core/gateway"
	project "grovehub/services/registry/client/project/dto"
)

func TestRegistryAdapterBindsCallerProjectToSchoolProject(t *testing.T) {
	callerPublic, callerPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	platformPublic, platformPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	platformKeys := coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
		"school-registry": {PublicKey: platformPublic, Issuer: "school", Subject: "school-integration", Scopes: []string{"registry.project.read"}, AllowDelegation: true},
	}}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/registry/restricted/projects/school-project" {
			t.Errorf("Registry request = %s %s", request.Method, request.URL.Path)
		}
		authorization := request.Header.Get("Authorization")
		if !strings.HasPrefix(authorization, "Bearer ") {
			t.Error("signed Platform credential missing")
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		claims, verifyErr := platformKeys.VerifyCredential(request.Context(), strings.TrimPrefix(authorization, "Bearer "))
		if verifyErr != nil || claims.TargetScope != "PROJECT" || claims.TargetProjectID != "school-project" || len(claims.Scopes) != 1 || claims.Scopes[0] != "registry.project.read" {
			t.Errorf("delegated claims = %+v, error = %v", claims, verifyErr)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer server.Close()

	credential, err := coregateway.SignWorkload("school-caller", "school", callerPrivate, coregateway.WorkloadClaims{
		Subject: "school-caller", Audience: "school", ExpiresAt: time.Now().Add(time.Minute), Scopes: []string{"registry.project.read"},
	})
	if err != nil {
		t.Fatal(err)
	}
	incoming := httptest.NewRequest(http.MethodGet, "/restricted/integration/registry/projects/caller-project", nil)
	incoming.Pattern = "GET /restricted/integration/registry/projects/{projectId}"
	incoming.SetPathValue("projectId", "caller-project")
	incoming.Header.Set("Authorization", "Bearer "+credential)
	verifier := coregateway.ScopedWorkloadVerifier{
		Credentials: coregateway.Ed25519Credentials{Keys: map[string]coregateway.TrustedWorkloadKey{
			"school-caller": {PublicKey: callerPublic, Issuer: "school", Subject: "school-caller", Scopes: []string{"registry.project.read"}, AllowDelegation: true},
		}},
		Audience: "school",
		Routes:   map[string]coregateway.RoutePolicy{incoming.Pattern: {Scope: "registry.project.read"}},
	}
	ctx, err := verifier.VerifyWorkload(incoming.Context(), incoming)
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := registryimpl.NewRemote(platformhelpers.WorkloadConfig{
		Origin: server.URL, ProjectID: "school-project", KeyID: "school-registry", Issuer: "school", Subject: "school-integration",
		Audience: "platform", PrivateKey: platformPrivate,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.GetProject(ctx, project.GetRequest{Params: project.Params{ProjectID: "caller-project"}}); err != nil {
		t.Fatal(err)
	}
}
