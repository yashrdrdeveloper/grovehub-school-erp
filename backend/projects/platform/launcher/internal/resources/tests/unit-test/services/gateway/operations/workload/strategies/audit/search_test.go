package audit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/audit"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

const project = "11111111-1111-4111-8111-111111111111"
const tenant = "22222222-2222-4222-8222-222222222222"

type actor struct{ deny bool }

func (a actor) VerifyAccess(_ context.Context, proof string) (session.Principal, error) {
	if proof != "secret" {
		return session.Principal{}, core.ErrWorkloadDenied
	}
	return session.Principal{ProjectID: project, TenantID: tenant, AccountID: "account", SessionID: "session", SessionGeneration: 1}, nil
}

func (a actor) AuthorizeProtectedRoute(_ context.Context, pattern string) error {
	if a.deny || pattern != "POST /audit/protected/search" {
		return core.ErrWorkloadDenied
	}
	return nil
}

type grants struct {
	deny, foreign bool
	calls         int
}

func (g *grants) Verify(ctx context.Context, r authorization.Request) (context.Context, error) {
	g.calls++
	if g.deny || r.Target != (scope.Target{Level: scope.Tenant, ProjectID: project, TenantID: tenant}) ||
		r.Capability != "audit.search" || !r.RequireDelegation || r.Method != "POST" || r.RequestURI != audit.SearchPath {
		return nil, core.ErrWorkloadDenied
	}
	caller := project
	if g.foreign {
		caller = "33333333-3333-4333-8333-333333333333"
	}
	return scope.WithVerifiedExecution(ctx, scope.Execution{Target: r.Target, Capability: r.Capability, CallerProjectID: caller, PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload"})
}

type fallback struct{ calls int }

func (f *fallback) VerifyWorkload(ctx context.Context, _ *http.Request) (context.Context, error) {
	f.calls++
	return ctx, nil
}

func TestRegistryAuditSearch(t *testing.T) {
	for _, tc := range []struct {
		name, proof                                                string
		grantDenied, foreign, rbacDenied, disabled, stale, allowed bool
	}{
		{"valid", "secret", false, false, false, false, false, true},
		{"bad proof", "bad", false, false, false, false, false, false},
		{"revoked grant", "secret", true, false, false, false, false, false},
		{"foreign project", "secret", false, true, false, false, false, false},
		{"RBAC denied", "secret", false, false, true, false, false, false},
		{"disabled", "secret", false, false, false, true, false, false},
		{"stale", "secret", false, false, false, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := &grants{deny: tc.grantDenied, foreign: tc.foreign}
			f := &fallback{}
			r := httptest.NewRequest("POST", audit.SearchPath, nil)
			r.Pattern = audit.SearchPattern
			r.Header.Set("Authorization", "Bearer token")
			r.Header.Set("X-GH-Identity-Proof", tc.proof)
			ctx := session.WithTenantCheck(r.Context(), func(context.Context, string) (int64, error) {
				if tc.disabled {
					return 0, session.ErrTenantDenied
				}
				if tc.stale {
					return 2, nil
				}
				return 1, nil
			})
			result, err := audit.WithRegistry(g, actor{tc.rbacDenied}, f).VerifyWorkload(ctx, r)
			if (err == nil) != tc.allowed || f.calls != 0 {
				t.Fatal("unexpected authorization or fallback", err)
			}
			if tc.allowed {
				execution, err := scope.Require(result, scope.Target{Level: scope.Tenant, ProjectID: project, TenantID: tenant}, "audit.search")
				if err != nil || execution.PrincipalType != scope.User || execution.PrincipalID != "account" || r.Header.Get("X-GH-Identity-Proof") != "" {
					t.Fatal("missing verified user", err)
				}
			}
		})
	}
}

func TestAuditSearchDispatch(t *testing.T) {
	ctx := context.Background()
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	next := &fallback{}
	registry := &grants{}
	v := audit.WithRegistry(registry, actor{}, next)
	request := func() *http.Request {
		r := httptest.NewRequest(http.MethodPost, audit.SearchPath, nil)
		r.Pattern = audit.SearchPattern
		return r
	}
	for _, input := range []context.Context{nil, cancelled} {
		if result, err := v.VerifyWorkload(input, request()); result != nil || err != core.ErrWorkloadDenied {
			t.Fatal("invalid context accepted")
		}
	}
	for _, r := range []*http.Request{nil, {}} {
		if result, err := v.VerifyWorkload(ctx, r); result != nil || err != core.ErrWorkloadDenied {
			t.Fatal("invalid request accepted")
		}
	}
	for _, change := range []func(*http.Request){
		func(r *http.Request) { r.Pattern = "GET " + audit.SearchPath },
		func(r *http.Request) { r.Method = http.MethodGet },
		func(r *http.Request) { r.URL.Path = "/other" },
		func(r *http.Request) { r.URL.RawPath = "/other" },
		func(r *http.Request) { r.URL.RawQuery = "tenant=other" },
		func(r *http.Request) { r.URL.ForceQuery = true },
		func(r *http.Request) { r.Header.Set("X-GH-Project-ID", project) },
	} {
		r := request()
		change(r)
		if result, err := v.VerifyWorkload(ctx, r); result != nil || err != core.ErrWorkloadDenied {
			t.Fatal("invalid Audit request accepted")
		}
	}
	if result, err := audit.WithRegistry(registry, nil, next).VerifyWorkload(ctx, request()); result != nil || err != core.ErrWorkloadDenied {
		t.Fatal("missing actor verifier accepted")
	}
	if registry.calls != 0 || next.calls != 0 {
		t.Fatal("invalid requests reached dependencies")
	}
	other := httptest.NewRequest(http.MethodGet, "/other", nil)
	other.Pattern = "GET /other"
	if result, err := v.VerifyWorkload(ctx, other); result != ctx || err != nil || next.calls != 1 {
		t.Fatal("unrelated route not dispatched")
	}
	if result, err := audit.WithRegistry(registry, actor{}, nil).VerifyWorkload(ctx, other); result != nil || err != core.ErrWorkloadDenied {
		t.Fatal("missing next verifier accepted")
	}
}
