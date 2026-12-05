package impl_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	"grovehub/services/foundation/internal/app/controller/person/restricted/impl"
)

type recordingPersonController struct{ calls int }

func (c *recordingPersonController) respond(w http.ResponseWriter) {
	c.calls++
	w.WriteHeader(http.StatusNoContent)
}
func (c *recordingPersonController) Create(w http.ResponseWriter, _ *http.Request)     { c.respond(w) }
func (c *recordingPersonController) Resolve(w http.ResponseWriter, _ *http.Request)    { c.respond(w) }
func (c *recordingPersonController) GetByGID(w http.ResponseWriter, _ *http.Request)   { c.respond(w) }
func (c *recordingPersonController) Update(w http.ResponseWriter, _ *http.Request)     { c.respond(w) }
func (c *recordingPersonController) Search(w http.ResponseWriter, _ *http.Request)     { c.respond(w) }
func (c *recordingPersonController) Deactivate(w http.ResponseWriter, _ *http.Request) { c.respond(w) }

func TestRestrictedPersonController(t *testing.T) {
	next := &recordingPersonController{}
	guard := impl.Restrict(next)
	for _, tc := range []struct {
		capability string
		invoke     func(restricted.PersonController, http.ResponseWriter, *http.Request)
	}{
		{"foundation.persons.create", restricted.PersonController.Create},
		{"foundation.persons.resolve", restricted.PersonController.Resolve},
		{"foundation.persons.get", restricted.PersonController.GetByGID},
		{"foundation.persons.update", restricted.PersonController.Update},
		{"foundation.persons.search", restricted.PersonController.Search},
		{"foundation.persons.deactivate", restricted.PersonController.Deactivate},
	} {
		t.Run(tc.capability, func(t *testing.T) {
			start := next.calls
			check := func(ctx context.Context, status int) {
				t.Helper()
				rec := httptest.NewRecorder()
				tc.invoke(guard, rec, httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx))
				if rec.Code != status || rec.Header().Get("Cache-Control") != "no-store" {
					t.Fatalf("unexpected response %d", rec.Code)
				}
			}
			check(context.Background(), http.StatusForbidden)
			for _, target := range []scope.Target{
				{Level: scope.Platform},
				{Level: scope.Project, ProjectID: "project"},
				{Level: scope.Tenant, ProjectID: "project", TenantID: "tenant"},
			} {
				capability := tc.capability
				if target.Level == scope.Platform {
					capability = "foundation.other"
				}
				ctx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{Target: target, Capability: capability, PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload"})
				if err != nil {
					t.Fatal(err)
				}
				check(ctx, http.StatusForbidden)
			}
			system, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{Target: scope.Target{Level: scope.Platform}, Capability: tc.capability, PrincipalType: scope.System, PrincipalID: "worker"})
			if err != nil {
				t.Fatal(err)
			}
			check(system, http.StatusForbidden)
			if next.calls != start {
				t.Fatal("denied request reached controller")
			}
			verified, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{Target: scope.Target{Level: scope.Platform}, Capability: tc.capability, PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload"})
			if err != nil {
				t.Fatal(err)
			}
			check(verified, http.StatusNoContent)
			if next.calls != start+1 {
				t.Fatal("allowed request did not reach controller")
			}
		})
	}
}
