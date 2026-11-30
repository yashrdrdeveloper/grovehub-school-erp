package launcher

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/internal/platformhttp"
	core "grovehub/libs/core/gateway"
)

type captureRegistryRequest func(*http.Request) (*http.Response, error)

func (f captureRegistryRequest) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestRegistryIdentitySigning(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	const tenant = "22222222-2222-4222-8222-222222222222"
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	origin, _ := url.Parse("https://platform.example")
	for _, tc := range []struct {
		method, path, capability, proof, level string
	}{
		{"POST", "/identity/restricted/auth/login", "identity.auth.login", "", "PROJECT"},
		{"POST", "/identity/restricted/auth/refresh", "identity.auth.refresh", "refresh", "PROJECT"},
		{"GET", "/identity/restricted/auth/me", "identity.auth.me", "access", "TENANT"},
		{"POST", "/identity/restricted/accounts/search", "identity.accounts.search", "access", "TENANT"},
	} {
		t.Run(tc.capability, func(t *testing.T) {
			calls := 0
			config := IdentityRegistryConfig{
				Origin: origin, ProjectID: project, Audience: "registry-audience",
				Issuer: "issuer", Subject: "workload", KeyID: "key", PrivateKey: private,
				ResolveTenant: func(_ context.Context, proof string) (string, error) {
					calls++
					if proof != "access" {
						t.Fatal("unexpected access proof")
					}
					return tenant, nil
				},
				Base: captureRegistryRequest(func(r *http.Request) (*http.Response, error) {
					verifier := core.Ed25519Credentials{Keys: map[string]core.TrustedWorkloadKey{
						"key": {PublicKey: public, Issuer: "issuer", Subject: "workload", Scopes: []string{tc.capability}},
					}}
					token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
					claims, err := verifier.VerifyCredential(r.Context(), token)
					if err != nil {
						t.Fatal(err)
					}
					wantTenant, wantHeader := "", project
					if tc.level == "TENANT" {
						wantTenant, wantHeader = tenant, ""
					}
					if claims.TargetScope != tc.level || claims.TargetProjectID != project ||
						claims.TargetTenantID != wantTenant || claims.RequestMethod != tc.method ||
						claims.RequestURI != tc.path || claims.Audience != "registry-audience" ||
						r.Header.Get("X-GH-Project-ID") != wantHeader ||
						r.Header.Get("X-GH-Identity-Proof") != tc.proof || r.Header.Get("Cookie") != "" {
						t.Fatalf("incorrect signed request: %+v", claims)
					}
					return &http.Response{StatusCode: 200, Header: make(http.Header), Body: http.NoBody}, nil
				}),
			}
			client, err := NewRegistryIdentityClient(config)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(tc.method, origin.String()+tc.path, nil)
			req.RequestURI = ""
			req = req.WithContext(platformhttp.WithIdentityProof(req.Context(), tc.proof))
			req.Header.Set("X-GH-Project-ID", "forged")
			req.Header.Set("X-GH-Identity-Proof", "forged")
			req.Header.Set("Cookie", "browser=secret")
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if (calls == 1) != (tc.level == "TENANT") {
				t.Fatal("incorrect tenant resolution")
			}
		})
	}
}

func TestRegistryIdentitySigningDenials(t *testing.T) {
	config := IdentityRegistryConfig{
		ProjectID: "11111111-1111-4111-8111-111111111111",
		ResolveTenant: func(context.Context, string) (string, error) {
			return "", errors.New("unverified session")
		},
	}
	policy := registryIdentityPolicy(config)
	for _, tc := range []struct{ method, path, proof string }{
		{"GET", "/identity/restricted/auth/me", ""},
		{"GET", "/identity/restricted/auth/me", "unverified"},
		{"POST", "/identity/restricted/auth/login", "unexpected"},
		{"POST", "/identity/restricted/auth/refresh", ""},
		{"GET", "/identity/restricted/auth/me?extra=x", "access"},
		{"GET", "/identity/restricted/auth/me?", "access"},
		{"GET", "/identity/protected/auth/me", "access"},
		{"GET", "/integrations/restricted/providers", "access"},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r = r.WithContext(platformhttp.WithIdentityProof(r.Context(), tc.proof))
		if _, err := policy(r); err == nil {
			t.Fatalf("unexpected signed request: %s", tc.path)
		}
	}
	if _, err := NewRegistryIdentityClient(IdentityRegistryConfig{}); err == nil {
		t.Fatal("invalid configuration accepted")
	}
}
