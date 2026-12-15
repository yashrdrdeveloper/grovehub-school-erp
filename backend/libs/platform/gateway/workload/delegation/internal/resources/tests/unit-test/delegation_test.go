package unit_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/gateway/workload/delegation"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

const (
	projectID  = "project-1"
	tenantID   = "tenant-1"
	capability = "audit.activity.search"
)

type actorVerifier struct {
	principal session.Principal
	err       error
}

func (v *actorVerifier) VerifyAccess(_ context.Context, secret string) (session.Principal, error) {
	if secret != "proof" {
		return session.Principal{}, errors.New("unexpected proof")
	}
	return v.principal, v.err
}

type registryVerifier struct {
	err     error
	request authorization.Request
}

func (v *registryVerifier) Verify(ctx context.Context, request authorization.Request) (context.Context, error) {
	v.request = request
	if v.err != nil {
		return nil, v.err
	}
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target:          request.Target,
		Capability:      request.Capability,
		CallerProjectID: projectID,
		PrincipalType:   scope.Workload,
		PrincipalID:     "integration",
		WorkloadID:      "integration",
	})
}

func TestVerifyDelegatesOnlyAfterWorkloadAndActorVerification(t *testing.T) {
	registry := &registryVerifier{}
	actors := &actorVerifier{principal: session.Principal{
		ProjectID: projectID, TenantID: tenantID, AccountID: "account-1", SessionID: "session-1", SessionGeneration: 2,
	}}
	request := httptest.NewRequest(http.MethodPost, "/audit/restricted/activity/search", nil)
	request.Pattern = "POST /audit/restricted/activity/search"
	request.Header.Set("Authorization", "Bearer workload-token")
	request.Header.Set("X-GH-Identity-Proof", "proof")
	authorized := false
	verified, err := delegation.Verify(context.Background(), request, registry, actors, capability, func(_ context.Context, actor session.Principal, pattern string) error {
		authorized = actor.AccountID == "account-1" && pattern == request.Pattern
		return nil
	})
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if !authorized {
		t.Fatal("owning service authorization callback was not called with the verified actor and route")
	}
	if registry.request.Target != (scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID}) || registry.request.Capability != capability || !registry.request.RequireDelegation {
		t.Fatalf("Registry request = %+v", registry.request)
	}
	principal, ok := session.PrincipalFrom(verified)
	if !ok || principal.AccountID != "account-1" {
		t.Fatalf("verified principal = %+v, %v", principal, ok)
	}
	if got := request.Header.Values("X-GH-Identity-Proof"); len(got) != 0 {
		t.Fatalf("identity proof was not consumed: %v", got)
	}
}

func TestVerifyFailsClosed(t *testing.T) {
	validRequest := func() *http.Request {
		request := httptest.NewRequest(http.MethodPost, "/audit/restricted/activity/search", nil)
		request.Pattern = "POST /audit/restricted/activity/search"
		request.Header.Set("Authorization", "Bearer workload-token")
		request.Header.Set("X-GH-Identity-Proof", "proof")
		return request
	}
	principal := session.Principal{ProjectID: projectID, TenantID: tenantID, AccountID: "account-1", SessionID: "session-1", SessionGeneration: 1}
	tests := []struct {
		name      string
		ctx       context.Context
		request   *http.Request
		registry  authorization.Verifier
		actors    session.AccessVerifier
		callback  delegation.AuthorizeActor
	}{
		{name: "canceled context", ctx: canceledContext(t), request: validRequest(), registry: &registryVerifier{}, actors: &actorVerifier{principal: principal}, callback: func(context.Context, session.Principal, string) error { return nil }},
		{name: "missing callback", ctx: context.Background(), request: validRequest(), registry: &registryVerifier{}, actors: &actorVerifier{principal: principal}},
		{name: "typed nil registry", ctx: context.Background(), request: validRequest(), registry: (*registryVerifier)(nil), actors: &actorVerifier{principal: principal}, callback: func(context.Context, session.Principal, string) error { return nil }},
		{name: "typed nil actor verifier", ctx: context.Background(), request: validRequest(), registry: &registryVerifier{}, actors: (*actorVerifier)(nil), callback: func(context.Context, session.Principal, string) error { return nil }},
		{name: "missing proof", ctx: context.Background(), request: httptest.NewRequest(http.MethodPost, "/audit/restricted/activity/search", nil), registry: &registryVerifier{}, actors: &actorVerifier{principal: principal}, callback: func(context.Context, session.Principal, string) error { return nil }},
		{name: "wrong route tier", ctx: context.Background(), request: func() *http.Request { r := validRequest(); r.Pattern = "POST /audit/protected/activity/search"; return r }(), registry: &registryVerifier{}, actors: &actorVerifier{principal: principal}, callback: func(context.Context, session.Principal, string) error { return nil }},
		{name: "Registry denial", ctx: context.Background(), request: validRequest(), registry: &registryVerifier{err: errors.New("denied")}, actors: &actorVerifier{principal: principal}, callback: func(context.Context, session.Principal, string) error { return nil }},
		{name: "service authorization denial", ctx: context.Background(), request: validRequest(), registry: &registryVerifier{}, actors: &actorVerifier{principal: principal}, callback: func(context.Context, session.Principal, string) error { return errors.New("denied") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := delegation.Verify(test.ctx, test.request, test.registry, test.actors, capability, test.callback)
			if err == nil {
				t.Fatal("Verify() unexpectedly succeeded")
			}
		})
	}
}

func canceledContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}
