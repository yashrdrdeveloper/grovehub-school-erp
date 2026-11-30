package workload_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/google/uuid"
	ginkgo "github.com/onsi/ginkgo/v2"

	. "grovehub/launcher/internal/src/services/gateway/operations/workload"
	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	school "grovehub/libs/platform/session"
)

type tenantIdentity struct{ tenant string }

func (i tenantIdentity) VerifyAccess(context.Context, string) (school.Principal, error) {
	return school.Principal{ProjectID: "11111111-1111-4111-8111-111111111111", TenantID: i.tenant, AccountID: "account", PersonGID: "person", SessionID: "session", SessionGeneration: 1}, nil
}

func (i tenantIdentity) VerifyDelegatedSession(context.Context, string) (school.Principal, error) {
	return school.Principal{}, errors.New("not used")
}

func (i tenantIdentity) AuthorizeProtectedRoute(context.Context, string) error {
	return nil
}

func verifyActorTenantEnforcement() {
	t := ginkgo.GinkgoT()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	id := uuid.NewString()
	scopes := []string{"integration.list", "audit.search", "integration.oauth.callback"}
	key := core.WorkloadKeyConfig{KeyID: "school", PublicKey: base64.RawURLEncoding.EncodeToString(pub), Issuer: "school", Subject: "school", Scopes: scopes}
	routes := map[string]core.RoutePolicy{}
	for _, pattern := range []string{"GET /integrations/restricted/connections", "POST /audit/restricted/search", "GET /integrations/restricted/connections/oauth/{provider}/callback"} {
		routes[pattern], _ = policies.Find(pattern)
	}

	raw, _ := json.Marshal(WorkloadConfig{Keys: []core.WorkloadKeyConfig{key}, Routes: routes})
	active := false
	generationNumber := int64(1)
	check := func(_ context.Context, tenant string) (int64, error) {
		if tenant != id {
			t.Fatal("untrusted tenant used", tenant)
		}

		if !active {
			return 0, school.ErrTenantDenied
		}

		return generationNumber, nil
	}
	v, err := NewPlatformWorkloads(string(raw), tenantIdentity{id}, nil, check)
	if err != nil {
		t.Fatal(err)
	}

	call := func(pattern string) (context.Context, error) {
		policy := routes[pattern]
		token, err := core.SignWorkload(key.KeyID, key.Issuer, priv, core.WorkloadClaims{Subject: key.Subject, Audience: "platform", Scopes: []string{policy.Scope}, ExpiresAt: time.Now().Add(time.Minute)})
		if err != nil {
			t.Fatal(err)
		}

		pieces := strings.SplitN(pattern, " ", 2)
		r := httptest.NewRequest(pieces[0], strings.ReplaceAll(pieces[1], "{provider}", "gmail"), nil)
		r.Pattern = pattern
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("X-GH-Identity-Proof", "opaque-proof")
		r.Header.Set("X-Tenant-ID", uuid.NewString())
		return v.VerifyWorkload(context.Background(), r)
	}
	if _, err = call("GET /integrations/restricted/connections"); err == nil {
		t.Fatal("disabled actor accepted")
	}

	if _, err = call("POST /audit/restricted/search"); err == nil {
		t.Fatal("disabled Audit actor accepted")
	}

	ctx, err := call("GET /integrations/restricted/connections/oauth/{provider}/callback")
	if err != nil || school.CheckTenant(ctx, id) == nil {
		t.Fatal("callback tenant policy not propagated", err)
	}

	active = true
	if _, err = call("GET /integrations/restricted/connections"); err != nil {
		t.Fatal("active actor denied", err)
	}

	generationNumber = 2
	if _, err = call("GET /integrations/restricted/connections"); err == nil {
		t.Fatal("old session restored after reactivation")
	}

	if _, err = call("POST /audit/restricted/search"); err == nil {
		t.Fatal("stale Audit session accepted")
	}
}

// @Testing suite=LauncherWorkloads
func TenantAccessSpecs() {
	ginkgo.Describe("TenantAccess", func() {
		ginkgo.It("Actor Tenant Enforcement", verifyActorTenantEnforcement)
	})
}
