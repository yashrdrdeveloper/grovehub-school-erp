package integration_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/integration"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/integration/client/principal"
	"grovehub/services/registry/client/authorization"
)

type actorVerifier struct {
	actor session.Principal
}

func (v actorVerifier) VerifyAccess(_ context.Context, proof string) (session.Principal, error) {
	if proof != "secret" {
		return session.Principal{}, core.ErrWorkloadDenied
	}
	return v.actor, nil
}

type grantVerifier struct {
	caller  string
	request authorization.Request
	deny    bool
}

func (v *grantVerifier) Verify(ctx context.Context, request authorization.Request) (context.Context, error) {
	v.request = request
	if v.deny {
		return nil, core.ErrWorkloadDenied
	}
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: request.Target, Capability: request.Capability,
		CallerProjectID: v.caller, PrincipalType: scope.Workload,
		PrincipalID: "integration-client", WorkloadID: "integration-client",
	})
}

func TestIntegrationRegistryDelegation(t *testing.T) {
	for _, tc := range []struct {
		name, pattern, method, proof string
		change                       func(*session.Principal, *grantVerifier)
		denied                       bool
	}{
		{"connection", "GET /integrations/restricted/connections/{id}", "GET", "secret", nil, false},
		{"catalog user", "GET /integrations/restricted/providers", "GET", "secret", nil, false},
		{"wrong proof", "GET /integrations/restricted/connections/{id}", "GET", "wrong", nil, true},
		{"missing person", "GET /integrations/restricted/connections/{id}", "GET", "secret", func(a *session.Principal, _ *grantVerifier) { a.PersonGID = "" }, true},
		{"foreign project", "GET /integrations/restricted/connections/{id}", "GET", "secret", func(_ *session.Principal, v *grantVerifier) { v.caller = "other" }, true},
		{"revoked grant", "GET /integrations/restricted/connections/{id}", "GET", "secret", func(_ *session.Principal, v *grantVerifier) { v.deny = true }, true},
		{"callback", "GET /integrations/restricted/connections/oauth/{provider}/callback", "GET", "secret", nil, true},
		{"other service", "GET /identity/restricted/auth/me", "GET", "secret", nil, true},
		{"wrong method", "GET /integrations/restricted/connections/{id}", "POST", "secret", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := session.Principal{ProjectID: "project", TenantID: "tenant", AccountID: "account",
				PersonGID: "person", SessionID: "session", SessionGeneration: 1}
			v := &grantVerifier{caller: a.ProjectID}
			if tc.change != nil {
				tc.change(&a, v)
			}
			r := httptest.NewRequest(tc.method, "/integrations/restricted/connections/one", nil)
			if tc.name == "catalog user" {
				r = httptest.NewRequest(tc.method, "/integrations/restricted/providers", nil)
			}
			r.Pattern = tc.pattern
			r.Header.Set("Authorization", "Bearer token")
			r.Header.Set("X-GH-Identity-Proof", tc.proof)
			ctx, err := integration.NewDelegated(v, actorVerifier{a}).VerifyWorkload(r.Context(), r)
			if tc.denied {
				if ctx != nil || !errors.Is(err, core.ErrWorkloadDenied) {
					t.Fatalf("unexpected authorization: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			p, ok := principal.From(ctx)
			capability := "integration.get"
			if tc.name == "catalog user" {
				capability = "integration.providers"
			}
			target := scope.Target{Level: scope.Tenant, ProjectID: a.ProjectID, TenantID: a.TenantID}
			execution, err := scope.Require(ctx, target, capability)
			if !ok || p.TenantID != a.TenantID || p.ActorGID != a.PersonGID ||
				err != nil || execution.PrincipalType != scope.User || execution.PrincipalID != a.AccountID ||
				!v.request.RequireDelegation || v.request.Target != target || v.request.Capability != capability ||
				v.request.RequestURI != r.URL.RequestURI() || r.Header.Get("X-GH-Identity-Proof") != "" {
				t.Fatalf("invalid verified execution: %+v, %+v, %v", p, execution, err)
			}
		})
	}
}

func TestIntegrationRegistryMissingDependencies(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/integrations/restricted/providers", nil)
	r.Pattern = "GET /integrations/restricted/providers"
	for _, req := range []*http.Request{nil, r} {
		if ctx, err := integration.NewDelegated(nil, nil).VerifyWorkload(context.Background(), req); ctx != nil || !errors.Is(err, core.ErrWorkloadDenied) {
			t.Fatal("missing dependency accepted")
		}
	}
}
