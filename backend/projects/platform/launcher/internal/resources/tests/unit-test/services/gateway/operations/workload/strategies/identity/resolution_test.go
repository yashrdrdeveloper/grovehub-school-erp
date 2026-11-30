package identity_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/identity"
	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

func TestSessionResolution(t *testing.T) {
	const tenant = "22222222-2222-4222-8222-222222222222"
	a := &actors{actor: session.Principal{
		ProjectID: projectID, TenantID: tenant, AccountID: "account",
		SessionID: "session", SessionGeneration: 2,
	}}
	v := &registry{project: projectID}
	mux := http.NewServeMux()
	identity.RegisterSessionResolution(mux, a)
	r := projectRequest(http.MethodPost, policies.SessionResolutionPath, true)
	ctx, err := identity.WithSessionResolution(v, nil).VerifyWorkload(r.Context(), r)
	if err != nil || v.request.Capability != policies.SessionResolutionCapability {
		t.Fatal("resolution workload not verified", err)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r.WithContext(ctx))
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" ||
		w.Body.String() != "{\"tenantId\":\""+tenant+"\"}\n" {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
	for _, tc := range []struct {
		name   string
		change func(*actors, *http.Request)
	}{
		{"foreign project", func(a *actors, _ *http.Request) { a.actor.ProjectID = "foreign" }},
		{"bad proof", func(_ *actors, r *http.Request) { r.Header.Set("X-GH-Identity-Proof", "wrong") }},
		{"missing proof", func(_ *actors, r *http.Request) { r.Header.Del("X-GH-Identity-Proof") }},
		{"revoked session", func(a *actors, _ *http.Request) { a.verifyErr = errors.New("revoked") }},
		{"missing tenant", func(a *actors, _ *http.Request) { a.actor.TenantID = "" }},
		{"stale generation", func(a *actors, _ *http.Request) { a.actor.SessionGeneration = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor := &actors{actor: a.actor}
			mux := http.NewServeMux()
			identity.RegisterSessionResolution(mux, actor)
			req := projectRequest(http.MethodPost, policies.SessionResolutionPath, true).WithContext(ctx)
			tc.change(actor, req)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			if w.Code != http.StatusForbidden || w.Body.Len() != 0 {
				t.Fatal("unauthorized disclosure")
			}
		})
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, projectRequest(http.MethodPost, policies.SessionResolutionPath, true))
	if w.Code != http.StatusForbidden {
		t.Fatal("unverified request accepted")
	}
	w = httptest.NewRecorder()
	other := scope.Target{Level: scope.Project, ProjectID: projectID}
	wrong, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{
		Target: other, Capability: "identity.auth.login", CallerProjectID: projectID,
		PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
	})
	if err != nil {
		t.Fatal(err)
	}
	mux.ServeHTTP(w, projectRequest(http.MethodPost, policies.SessionResolutionPath, true).WithContext(wrong))
	if w.Code != http.StatusForbidden {
		t.Fatal("wrong capability accepted")
	}
	if _, err := identity.WithSessionResolution(v, nil).VerifyWorkload(context.Background(), nil); !errors.Is(err, core.ErrWorkloadDenied) {
		t.Fatal("nil request accepted")
	}
	if _, err := identity.WithSessionResolution(v, nil).VerifyWorkload(context.Background(), request()); !errors.Is(err, core.ErrWorkloadDenied) {
		t.Fatal("unrelated request accepted")
	}
	if _, err := identity.WithSessionResolution(v, identity.NewProject(v)).VerifyWorkload(context.Background(), projectRequest(http.MethodPost, "/identity/restricted/auth/login", false)); err != nil {
		t.Fatal("unrelated route was not dispatched", err)
	}
}
