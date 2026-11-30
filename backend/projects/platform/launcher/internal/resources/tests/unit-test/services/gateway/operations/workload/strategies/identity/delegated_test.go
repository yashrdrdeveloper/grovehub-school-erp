package identity_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/identity"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

type registry struct {
	request authorization.Request
	project string
	err     error
	calls   int
}

func (v *registry) Verify(ctx context.Context, request authorization.Request) (context.Context, error) {
	v.request = request
	v.calls++
	if v.err != nil {
		return nil, v.err
	}
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: request.Target, Capability: request.Capability,
		CallerProjectID: v.project, PrincipalType: scope.Workload,
		PrincipalID: "workload", WorkloadID: "workload",
	})
}

type actors struct {
	actor      session.Principal
	verifyErr  error
	policyErr  error
	policyPath string
}

func (a *actors) VerifyAccess(_ context.Context, secret string) (session.Principal, error) {
	if secret != "secret" {
		return session.Principal{}, errors.New("wrong proof")
	}
	return a.actor, a.verifyErr
}

func (a *actors) AuthorizeProtectedRoute(ctx context.Context, pattern string) error {
	a.policyPath = pattern
	if principal, ok := session.PrincipalFrom(ctx); !ok || principal != a.actor {
		return errors.New("missing authenticated principal")
	}
	return a.policyErr
}

func request() *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/identity/restricted/auth/me", nil)
	r.Pattern = "GET /identity/restricted/auth/me"
	r.Header.Set("Authorization", "Bearer token")
	r.Header.Set("X-GH-Identity-Proof", "secret")
	return r
}

func TestDelegatedIdentityAuthorization(t *testing.T) {
	const project = "project-a"
	a := &actors{actor: session.Principal{
		ProjectID: project, TenantID: "tenant-a", AccountID: "account",
		SessionID: "session", SessionGeneration: 1,
	}}
	v := &registry{project: project}
	s := identity.NewDelegated(v, a)
	r := request()
	ctx, err := s.VerifyWorkload(r.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	target := scope.Target{Level: scope.Tenant, ProjectID: project, TenantID: "tenant-a"}
	execution, err := scope.Require(ctx, target, "identity.auth.me")
	if err != nil || execution.PrincipalType != scope.User || execution.PrincipalID != "account" ||
		execution.WorkloadID != "workload" || execution.SessionID != "session" {
		t.Fatalf("unexpected execution: %+v, %v", execution, err)
	}
	if !v.request.RequireDelegation || v.request.Target != target ||
		v.request.Method != http.MethodGet || v.request.RequestURI != "/identity/restricted/auth/me" ||
		a.policyPath != "GET /identity/protected/auth/me" || r.Header.Get("X-GH-Identity-Proof") != "" {
		t.Fatal("incorrect delegation or proof handling")
	}

	for _, tc := range []struct {
		name   string
		change func(*http.Request, *registry, *actors)
	}{
		{"foreign project", func(_ *http.Request, v *registry, _ *actors) { v.project = "project-b" }},
		{"revoked grant", func(_ *http.Request, v *registry, _ *actors) { v.err = errors.New("denied") }},
		{"missing bearer", func(r *http.Request, _ *registry, _ *actors) { r.Header.Del("Authorization") }},
		{"wrong scheme", func(r *http.Request, _ *registry, _ *actors) { r.Header.Set("Authorization", "Basic token") }},
		{"invalid bearer token", func(r *http.Request, _ *registry, _ *actors) { r.Header.Set("Authorization", "Bearer invalid token") }},
		{"invalid account identifier", func(_ *http.Request, _ *registry, a *actors) { a.actor.AccountID = " account" }},
		{"invalid proof", func(r *http.Request, _ *registry, _ *actors) { r.Header.Set("X-GH-Identity-Proof", "bad") }},
		{"duplicate proof", func(r *http.Request, _ *registry, _ *actors) { r.Header.Add("X-GH-Identity-Proof", "secret") }},
		{"browser cookie", func(r *http.Request, _ *registry, _ *actors) { r.Header.Set("Cookie", "session=x") }},
		{"invalid session", func(_ *http.Request, _ *registry, a *actors) { a.verifyErr = errors.New("denied") }},
		{"missing tenant", func(_ *http.Request, _ *registry, a *actors) { a.actor.TenantID = "" }},
		{"stale generation", func(_ *http.Request, _ *registry, a *actors) { a.actor.SessionGeneration = 0 }},
		{"RBAC denied", func(_ *http.Request, _ *registry, a *actors) { a.policyErr = errors.New("denied") }},
		{"wrong method", func(r *http.Request, _ *registry, _ *actors) { r.Method = http.MethodPost }},
		{"public route", func(r *http.Request, _ *registry, _ *actors) { r.Pattern = "GET /identity/public/auth/me" }},
		{"pre-session route", func(r *http.Request, _ *registry, _ *actors) { r.Pattern = "POST /identity/restricted/auth/login" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor := &actors{actor: a.actor}
			verifier := &registry{project: project}
			r := request()
			tc.change(r, verifier, actor)
			if ctx, err := identity.NewDelegated(verifier, actor).VerifyWorkload(r.Context(), r); ctx != nil || !errors.Is(err, core.ErrWorkloadDenied) {
				t.Fatalf("request accepted: %v", err)
			}
		})
	}
}

func TestDelegatedMissingDependencies(t *testing.T) {
	ctx := context.Background()
	for _, s := range []*identity.Delegated{identity.NewDelegated(nil, &actors{}), identity.NewDelegated(&registry{}, nil)} {
		if _, err := s.VerifyWorkload(ctx, request()); !errors.Is(err, core.ErrWorkloadDenied) {
			t.Fatal("missing dependency accepted")
		}
	}
}
