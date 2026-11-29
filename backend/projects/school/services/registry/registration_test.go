package registry_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/client/tenant"
	core "grovehub/libs/core/gateway"
)

// registrationFixture tests the real client against a signed, exact-target
// mock Registry; the lifecycle suite uses the actual Platform service.
func registrationFixture(t *testing.T, records map[string]string) *tenant.Client {
	t.Helper()
	const projectID = "10000000-0000-4000-8000-000000000001"
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil { t.Fatal(err) }
	credentials := core.Ed25519Credentials{Keys: map[string]core.TrustedWorkloadKey{
		"registration": {PublicKey:public, Issuer:"registration", Subject:"registration", Scopes:[]string{"registry.tenant.read"}},
	}}
	prefix := "/registry/restricted/projects/"+projectID+"/tenants/"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path,prefix)
		claims, err := credentials.VerifyCredential(r.Context(),strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "))
		if err != nil || r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path,prefix) ||
			claims.TargetScope != "TENANT" || claims.TargetProjectID != projectID || claims.TargetTenantID != id ||
			claims.RequestURI != r.URL.RequestURI() || claims.RequestMethod != r.Method || claims.Audience != "platform" ||
			len(claims.Scopes) != 1 || claims.Scopes[0] != "registry.tenant.read" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		code, ok := records[id]
		if !ok { w.WriteHeader(http.StatusForbidden); return }
		w.Header().Set("Content-Type","application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"success":true,"data":map[string]any{
			"projectId":projectID,"tenantId":id,"externalReference":code,"status":"DISABLED","version":1,"sessionGeneration":1,
			"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z",
		}})
	}))
	t.Cleanup(server.Close)
	client, err := tenant.New(tenant.Config{Origin:server.URL,ProjectID:projectID,Audience:"platform",Issuer:"registration",Subject:"registration",KeyID:"registration",PrivateKey:base64.RawURLEncoding.EncodeToString(private)})
	if err != nil { t.Fatal(err) }
	return client
}
