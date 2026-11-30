package impl_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	controller "grovehub/services/identity/internal/app/controller/session/restricted/impl"
	"grovehub/services/identity/internal/app/routes"
)

type access struct {
	actor session.Principal
	err   error
}

func (a access) VerifyAccess(_ context.Context, proof string) (session.Principal, error) {
	if proof != "secret" {
		return session.Principal{}, errors.New("invalid proof")
	}
	return a.actor, a.err
}

func TestSessionResolution(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	const tenant = "22222222-2222-4222-8222-222222222222"
	actor := session.Principal{ProjectID: project, TenantID: tenant, AccountID: "account", SessionID: "session", SessionGeneration: 2}
	execution := scope.Execution{
		Target:     scope.Target{Level: scope.Project, ProjectID: project},
		Capability: "identity.auth.session.resolve", CallerProjectID: project,
		PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
	}
	for _, tc := range []struct {
		name   string
		change func(*access, *scope.Execution, *http.Request)
		want   int
	}{
		{"valid", func(*access, *scope.Execution, *http.Request) {}, 200},
		{"foreign project", func(a *access, _ *scope.Execution, _ *http.Request) { a.actor.ProjectID = "foreign" }, 403},
		{"bad proof", func(_ *access, _ *scope.Execution, r *http.Request) { r.Header.Set("X-GH-Identity-Proof", "bad") }, 403},
		{"missing proof", func(_ *access, _ *scope.Execution, r *http.Request) { r.Header.Del("X-GH-Identity-Proof") }, 403},
		{"duplicate proof", func(_ *access, _ *scope.Execution, r *http.Request) { r.Header.Add("X-GH-Identity-Proof", "secret") }, 403},
		{"revoked session", func(a *access, _ *scope.Execution, _ *http.Request) { a.err = errors.New("revoked") }, 403},
		{"missing tenant", func(a *access, _ *scope.Execution, _ *http.Request) { a.actor.TenantID = "" }, 403},
		{"stale generation", func(a *access, _ *scope.Execution, _ *http.Request) { a.actor.SessionGeneration = 0 }, 403},
		{"wrong capability", func(_ *access, e *scope.Execution, _ *http.Request) { e.Capability = "identity.auth.login" }, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, e := access{actor: actor}, execution
			r := httptest.NewRequest(http.MethodPost, "/identity/restricted/auth/session/resolve", nil)
			r.Header.Set("X-GH-Identity-Proof", "secret")
			tc.change(&a, &e, r)
			ctx, err := scope.WithVerifiedExecution(r.Context(), e)
			if err != nil {
				t.Fatal(err)
			}
			mux := http.NewServeMux()
			routes.RegisterSessionResolution(mux, controller.New(a))
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r.WithContext(ctx))
			if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("unexpected status: %d", w.Code)
			}
			if tc.want == 200 && w.Body.String() != "{\"tenantId\":\""+tenant+"\"}\n" {
				t.Fatal("unexpected resolution response")
			}
		})
	}
}
