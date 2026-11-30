package launcher

import (
	"crypto/ed25519"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/internal/platformhttp"
	core "grovehub/libs/core/gateway"
)

func TestDefaultRegistryTenantResolution(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	const tenant = "22222222-2222-4222-8222-222222222222"
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	origin, _ := url.Parse("https://platform.example")
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   bool
	}{
		{"resolved", 200, "{\"tenantId\":\""+tenant+"\"}", true},
		{"denied", 403, "", false},
		{"invalid response", 200, "{\"tenantId\":\"invalid\"}", false},
		{"oversized response", 200, strings.Repeat("x", 257), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client, err := NewRegistryIdentityClient(IdentityRegistryConfig{
				Origin: origin, ProjectID: project, Audience: "registry-audience",
				Issuer: "issuer", Subject: "workload", KeyID: "key", PrivateKey: private,
				Base: captureRegistryRequest(func(r *http.Request) (*http.Response, error) {
					calls++
					verifier := core.Ed25519Credentials{Keys: map[string]core.TrustedWorkloadKey{
						"key": {PublicKey: public, Issuer: "issuer", Subject: "workload", Scopes: []string{"identity.auth.session.resolve", "identity.auth.me"}},
					}}
					claims, err := verifier.VerifyCredential(r.Context(), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
					if err != nil {
						t.Fatal(err)
					}
					if r.Header.Get("X-GH-Identity-Proof") != "opaque-secret" || claims.TargetProjectID != project {
						t.Fatal("incorrect proof or project")
					}
					if calls == 1 {
						if r.Method != http.MethodPost || r.URL.Path != resolutionPath ||
							claims.TargetScope != "PROJECT" || claims.Scopes[0] != "identity.auth.session.resolve" ||
							r.Header.Get("X-GH-Project-ID") != project {
							t.Fatal("incorrect resolution request")
						}
						return &http.Response{StatusCode: tc.status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(tc.body))}, nil
					}
					if !tc.want || calls != 2 || claims.TargetScope != "TENANT" || claims.TargetTenantID != tenant ||
						claims.Scopes[0] != "identity.auth.me" || r.Header.Get("X-GH-Project-ID") != "" {
						t.Fatal("incorrect delegated request")
					}
					return &http.Response{StatusCode: 200, Header: make(http.Header), Body: http.NoBody}, nil
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodGet, origin.String()+"/identity/restricted/auth/me", nil)
			req.RequestURI = ""
			req = req.WithContext(platformhttp.WithIdentityProof(req.Context(), "opaque-secret"))
			resp, err := client.Do(req)
			if (err == nil) != tc.want {
				t.Fatalf("unexpected signing result: %v", err)
			}
			if resp != nil {
				resp.Body.Close()
			}
			wantCalls := 1
			if tc.want {
				wantCalls = 2
			}
			if calls != wantCalls {
				t.Fatalf("unexpected network calls: %d", calls)
			}
		})
	}
}
