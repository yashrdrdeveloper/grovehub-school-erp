package launcher

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/internal/platformhttp"
	core "grovehub/libs/core/gateway"
)

func TestRegistryIntegrationSigning(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	const tenant = "22222222-2222-4222-8222-222222222222"
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	origin, _ := url.Parse("https://platform.example")
	path := "/integrations/restricted/connections/" + tenant
	config := IntegrationRegistryConfig{
		Origin: origin, ProjectID: project, Audience: "platform",
		Issuer: "issuer", Subject: "integration-client", KeyID: "integration-key", PrivateKey: private,
		ResolveTenant: func(_ context.Context, proof string) (string, error) {
			if proof != "access" {
				return "", errors.New("invalid proof")
			}
			return tenant, nil
		},
		Base: captureRegistryRequest(func(r *http.Request) (*http.Response, error) {
			verifier := core.Ed25519Credentials{Keys: map[string]core.TrustedWorkloadKey{
				"integration-key": {PublicKey: public, Issuer: "issuer", Subject: "integration-client", Scopes: []string{"integration.get"}},
			}}
			claims, err := verifier.VerifyCredential(r.Context(), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			if err != nil {
				t.Fatal(err)
			}
			if claims.TargetScope != "TENANT" || claims.TargetProjectID != project ||
				claims.TargetTenantID != tenant || claims.RequestMethod != http.MethodGet ||
				claims.RequestURI != path || r.Header.Get("X-GH-Identity-Proof") != "access" ||
				r.Header.Get("Cookie") != "" {
				t.Fatalf("invalid signed request: %+v", claims)
			}
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: http.NoBody}, nil
		}),
	}
	client, err := NewRegistryIntegrationClient(config)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, origin.String()+path, nil)
	r.RequestURI = ""
	r = r.WithContext(platformhttp.WithIdentityProof(r.Context(), "access"))
	r.Header.Set("Cookie", "browser=secret")
	r.Header.Set("X-GH-Identity-Proof", "forged")
	resp, err := client.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	for _, tc := range []struct{ path, proof string }{
		{path, ""},
		{path, "unverified"},
		{path + "?extra=x", "access"},
		{path + "?", "access"},
		{"/integrations/restricted/connections/oauth/gmail/callback?code=x&state=y", "access"},
		{"/identity/restricted/auth/me", "access"},
		{"/integrations/protected/providers", "access"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req = req.WithContext(platformhttp.WithIdentityProof(req.Context(), tc.proof))
		if _, err := registryIntegrationPolicy(config)(req); err == nil {
			t.Fatalf("unexpected signed request: %s", tc.path)
		}
	}
	config.ResolveTenant = nil
	if _, err := NewRegistryIntegrationClient(config); err == nil {
		t.Fatal("missing resolver accepted")
	}
}

func TestRegistryIntegrationCallbackSigning(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	origin, _ := url.Parse("https://platform.example")
	path := "/integrations/restricted/connections/oauth/gmail/callback?code=code&state=" +
		base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	config := IntegrationRegistryConfig{
		Origin: origin, ProjectID: project, Audience: "platform",
		Issuer: "issuer", Subject: "integration-client", KeyID: "integration-key", PrivateKey: private,
		ResolveTenant: func(context.Context, string) (string, error) {
			t.Fatal("callback must not resolve a browser session")
			return "", core.ErrWorkloadDenied
		},
		Base: captureRegistryRequest(func(r *http.Request) (*http.Response, error) {
			verifier := core.Ed25519Credentials{Keys: map[string]core.TrustedWorkloadKey{
				"integration-key": {PublicKey: public, Issuer: "issuer", Subject: "integration-client", Scopes: []string{"integration.oauth.callback"}},
			}}
			claims, err := verifier.VerifyCredential(r.Context(), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			if err != nil {
				t.Fatal(err)
			}
			if claims.TargetScope != "PROJECT" || claims.TargetProjectID != project ||
				claims.TargetTenantID != "" || claims.RequestMethod != http.MethodGet ||
				claims.RequestURI != path || r.Header.Get("X-GH-Project-ID") != project ||
				r.Header.Get("X-GH-Identity-Proof") != "" || r.Header.Get("Cookie") != "" {
				t.Fatalf("invalid callback signing: %+v", claims)
			}
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: http.NoBody}, nil
		}),
	}
	client, err := NewRegistryIntegrationClient(config)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, origin.String()+path, nil)
	req.RequestURI = ""
	req.Header.Set("X-GH-Project-ID", "forged")
	req.Header.Set("X-GH-Identity-Proof", "forged")
	req.Header.Set("Cookie", "browser=secret")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

func TestSchoolIntegrationConfig(t *testing.T) {
	_, audit, err := ed25519.GenerateKey(nil)
	if err != nil { t.Fatal(err) }
	_, identity, err := ed25519.GenerateKey(nil)
	if err != nil { t.Fatal(err) }
	_, integration, err := ed25519.GenerateKey(nil)
	if err != nil { t.Fatal(err) }
	origin, _ := url.Parse("https://platform.example")
	const prefix = "SCHOOL_INTEGRATION_WORKLOAD_"
	values := map[string]string{
		"SCHOOL_PLATFORM_PROJECT_ID": "11111111-1111-4111-8111-111111111111",
		"SCHOOL_AUDIT_WORKLOAD_KEY_ID": "audit",
		"SCHOOL_IDENTITY_WORKLOAD_KEY_ID": "identity",
		"SCHOOL_IDENTITY_WORKLOAD_ISSUER": "identity",
		"SCHOOL_IDENTITY_WORKLOAD_SUBJECT": "identity",
		prefix+"AUDIENCE": "platform",
		prefix+"ISSUER": "integration",
		prefix+"SUBJECT": "integration",
		prefix+"KEY_ID": "integration",
		prefix+"PRIVATE_KEY": base64.RawURLEncoding.EncodeToString(integration),
	}
	lookup := func(key string) string { return values[key] }
	config, err := schoolIntegrationConfig(origin, lookup, audit, identity)
	if err != nil || config.KeyID != "integration" || config.Base == nil {
		t.Fatal("valid independent credential rejected", err)
	}
	for _, tc := range []struct{ key, value string }{
		{prefix+"KEY_ID", "identity"},
		{prefix+"KEY_ID", "audit"},
		{prefix+"PRIVATE_KEY", base64.RawURLEncoding.EncodeToString(audit)},
		{prefix+"PRIVATE_KEY", base64.RawURLEncoding.EncodeToString(identity)},
		{prefix+"PRIVATE_KEY", ""},
		{prefix+"AUDIENCE", ""},
		{prefix+"ISSUER", ""},
		{prefix+"SUBJECT", ""},
		{"SCHOOL_PLATFORM_PROJECT_ID", "invalid"},
	} {
		old := values[tc.key]
		values[tc.key] = tc.value
		if _, err := schoolIntegrationConfig(origin, lookup, audit, identity); err == nil {
			t.Errorf("invalid configuration accepted: %s", tc.key)
		}
		values[tc.key] = old
	}
	badOrigin, _ := url.Parse("http://platform.example")
	if _, err := schoolIntegrationConfig(badOrigin, lookup, audit, identity); err == nil {
		t.Fatal("insecure remote origin accepted")
	}
}
