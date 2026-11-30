package integration_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/integration"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	mail "grovehub/services/integration/client/mail"
)

type nextVerifier struct {
	calls int
}

func (v *nextVerifier) VerifyWorkload(ctx context.Context, _ *http.Request) (context.Context, error) {
	v.calls++
	return ctx, nil
}

func TestRegistryIntegrationDispatch(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	const tenant = "22222222-2222-4222-8222-222222222222"
	actor := actorVerifier{session.Principal{ProjectID: project, TenantID: tenant, AccountID: "account", PersonGID: "person", SessionID: "session", SessionGeneration: 1}}
	callback := "/integrations/restricted/connections/oauth/gmail/callback?code=code&state=" + base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	for _, tc := range []struct {
		name, method, pattern, path, proof, capability string
		level                                          scope.Level
		deny, fallback, revoked                        bool
	}{
		{"catalog workload", "GET", integration.CatalogPattern, integration.CatalogPath, "", integration.CatalogCapability, scope.Platform, false, false, false},
		{"catalog user", "GET", integration.CatalogPattern, integration.CatalogPath, "secret", "integration.providers", scope.Tenant, false, false, false},
		{"catalog bad proof", "GET", integration.CatalogPattern, integration.CatalogPath, "bad", "", "", true, false, false},
		{"catalog revoked", "GET", integration.CatalogPattern, integration.CatalogPath, "", integration.CatalogCapability, scope.Platform, true, false, true},
		{"connections", "GET", "GET /integrations/restricted/connections", "/integrations/restricted/connections", "secret", "integration.list", scope.Tenant, false, false, false},
		{"connections revoked", "GET", "GET /integrations/restricted/connections", "/integrations/restricted/connections", "secret", "integration.list", scope.Tenant, true, false, true},
		{"callback", "GET", integration.CallbackPattern, callback, "", integration.CallbackCapability, scope.Project, false, false, false},
		{"callback revoked", "GET", integration.CallbackPattern, callback, "", integration.CallbackCapability, scope.Project, true, false, true},
		{"unknown Integration", "GET", "GET /integrations/restricted/unknown", "/integrations/restricted/unknown", "", "", "", true, false, false},
		{"webhook", "POST", "POST /integrations/restricted/webhooks/gmail", "/integrations/restricted/webhooks/gmail", "", "", "", false, true, false},
		{"reconciliation foreign project", "POST", "POST " + mail.ReconciliationPath, mail.ReconciliationPath, "", mail.ReconciliationScope, scope.Platform, true, false, false},
		{"audit", "POST", "POST /audit/restricted/search", "/audit/restricted/search", "", "", "", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next := &nextVerifier{}
			grants := &grantVerifier{caller: project, deny: tc.revoked}
			r := httptest.NewRequest(tc.method, tc.path, nil)
			r.Pattern = tc.pattern
			r.Header.Set("Authorization", "Bearer token")
			if tc.proof != "" {
				r.Header.Set("X-GH-Identity-Proof", tc.proof)
			}
			if tc.pattern == integration.CallbackPattern {
				r.Header.Set(integration.ProjectHeader, project)
			}
			ctx, err := integration.WithRegistry(grants, actor, next).VerifyWorkload(r.Context(), r)
			if (err != nil) != tc.deny || (ctx == nil) != tc.deny {
				t.Fatalf("unexpected decision: %v", err)
			}
			if (next.calls == 1) != tc.fallback {
				t.Fatal("unexpected fallback")
			}
			if tc.capability != "" && (grants.request.Capability != tc.capability || grants.request.Target.Level != tc.level) {
				t.Fatalf("incorrect Registry request: %+v", grants.request)
			}
		})
	}
}

func TestRegistryIntegrationDispatchRejectsInvalidInputs(t *testing.T) {
	registry := &grantVerifier{}
	next := &nextVerifier{}
	v := integration.WithRegistry(registry, nil, next)
	ctx := context.Background()
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	r := httptest.NewRequest(http.MethodGet, integration.CatalogPath, nil)
	r.Pattern = integration.CatalogPattern
	for _, input := range []context.Context{nil, cancelled} {
		if result, err := v.VerifyWorkload(input, r); result != nil || err != core.ErrWorkloadDenied {
			t.Fatal("invalid context accepted")
		}
	}
	for _, request := range []*http.Request{nil, {}} {
		if result, err := v.VerifyWorkload(ctx, request); result != nil || err != core.ErrWorkloadDenied {
			t.Fatal("invalid request accepted")
		}
	}
	other := httptest.NewRequest(http.MethodGet, "/audit/restricted/search", nil)
	other.Pattern = "GET /audit/restricted/search"
	if result, err := integration.WithRegistry(registry, nil, nil).VerifyWorkload(ctx, other); result != nil || err != core.ErrWorkloadDenied {
		t.Fatal("missing downstream verifier accepted")
	}
	if next.calls != 0 || registry.request.Capability != "" {
		t.Fatal("invalid input reached a dependency")
	}
}
