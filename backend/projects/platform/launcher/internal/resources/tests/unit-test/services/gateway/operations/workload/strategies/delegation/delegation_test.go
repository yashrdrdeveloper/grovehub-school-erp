package delegation_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/delegation"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

type accessVerifier struct {
	actor session.Principal
}

func (v accessVerifier) VerifyAccess(_ context.Context, _ string) (session.Principal, error) {
	return v.actor, nil
}

type grantVerifier struct {
	request authorization.Request
	calls   int
}

func (v *grantVerifier) Verify(ctx context.Context, request authorization.Request) (context.Context, error) {
	v.request = request
	v.calls++
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: request.Target, Capability: request.Capability,
		CallerProjectID: request.Target.ProjectID, PrincipalType: scope.Workload,
		PrincipalID: "consumer", WorkloadID: "consumer",
	})
}

func TestDelegationRequiresOwningServicePolicy(t *testing.T) {
	const capability = "integration.get"
	actor := session.Principal{
		ProjectID: "project-a", TenantID: "tenant-a", AccountID: "account",
		PersonGID: "person", SessionID: "session", SessionGeneration: 1,
	}
	target := scope.Target{Level: scope.Tenant, ProjectID: actor.ProjectID, TenantID: actor.TenantID}
	for _, tc := range []struct {
		name    string
		pattern string
		policy  bool
		deny    bool
	}{
		{"service policy accepts", "GET /integrations/restricted/connections/{id}", true, false},
		{"service policy denies", "GET /integrations/restricted/connections/{id}", true, true},
		{"missing policy", "GET /integrations/restricted/connections/{id}", false, true},
		{"public route", "GET /integrations/public/connections/{id}", true, true},
		{"methodless route", "/integrations/restricted/connections/{id}", true, true},
		{"wrong method", "POST /integrations/restricted/connections/{id}", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/integrations/restricted/connections/one", nil)
			r.Pattern = tc.pattern
			r.Header.Set("Authorization", "Bearer token")
			r.Header.Set("X-GH-Identity-Proof", "proof")
			r.Header.Set("X-GH-Project-ID", "foreign")
			v := &grantVerifier{}
			calls := 0
			var policy delegation.AuthorizeActor
			if tc.policy {
				policy = func(ctx context.Context, principal session.Principal, pattern string) error {
					calls++
					execution, err := scope.Require(ctx, target, capability)
					actual, ok := session.PrincipalFrom(ctx)
					if err != nil || !ok || actual != actor || principal != actor ||
						pattern != tc.pattern || execution.PrincipalType != scope.User ||
						execution.PrincipalID != actor.AccountID || execution.WorkloadID != "consumer" ||
						execution.SessionID != actor.SessionID {
						t.Fatal("policy did not receive authenticated execution")
					}
					if tc.deny {
						return errors.New("service denied")
					}
					return nil
				}
			}
			ctx, err := delegation.Verify(r.Context(), r, v, accessVerifier{actor}, capability, policy)
			if tc.deny {
				if ctx != nil || !errors.Is(err, core.ErrWorkloadDenied) || r.Header.Get("X-GH-Identity-Proof") != "proof" {
					t.Fatalf("denial did not fail closed: %v", err)
				}
			} else if err != nil || ctx == nil || r.Header.Get("X-GH-Identity-Proof") != "" {
				t.Fatalf("verified request failed: %v", err)
			}
			expectedCalls := 0
			if tc.policy && tc.pattern == "GET /integrations/restricted/connections/{id}" {
				expectedCalls = 1
			}
			if calls != expectedCalls || v.calls != expectedCalls {
				t.Fatalf("unexpected grant/policy calls: %d/%d", v.calls, calls)
			}
			if expectedCalls == 1 && (v.request.Target != target || !v.request.RequireDelegation ||
				v.request.Capability != capability || v.request.Method != r.Method ||
				v.request.RequestURI != r.URL.RequestURI()) {
				t.Fatalf("grant did not bind exact request: %+v", v.request)
			}
		})
	}
}
