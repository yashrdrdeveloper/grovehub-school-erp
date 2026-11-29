package impl

import (
	"net/http"

	"grovehub/libs/platform/scope"
	"grovehub/services/foundation/internal/app/controller/person/protected"
)

// Restrict is the external HTTP boundary for platform-global person records.
// The private in-process client intentionally uses a separate controller mux.
func Restrict(next protected.PersonController) protected.PersonController {
	return &restrictedController{next: next}
}

type restrictedController struct {
	next protected.PersonController
}

func (c *restrictedController) allow(w http.ResponseWriter, r *http.Request, capability string) bool {
	w.Header().Set("Cache-Control", "no-store")
	if r != nil && c.next != nil {
		execution, err := scope.Require(r.Context(), scope.Target{Level: scope.Platform}, capability)
		if err == nil && scope.ValidateExecution(execution) == nil && execution.PrincipalType == scope.Workload {
			return true
		}
	}
	w.WriteHeader(http.StatusForbidden)
	return false
}

func (c *restrictedController) Create(w http.ResponseWriter, r *http.Request) {
	if c.allow(w, r, "foundation.persons.create") {
		c.next.Create(w, r)
	}
}

func (c *restrictedController) GetByGID(w http.ResponseWriter, r *http.Request) {
	if c.allow(w, r, "foundation.persons.get") {
		c.next.GetByGID(w, r)
	}
}

func (c *restrictedController) Update(w http.ResponseWriter, r *http.Request) {
	if c.allow(w, r, "foundation.persons.update") {
		c.next.Update(w, r)
	}
}

func (c *restrictedController) Search(w http.ResponseWriter, r *http.Request) {
	if c.allow(w, r, "foundation.persons.search") {
		c.next.Search(w, r)
	}
}

func (c *restrictedController) Deactivate(w http.ResponseWriter, r *http.Request) {
	if c.allow(w, r, "foundation.persons.deactivate") {
		c.next.Deactivate(w, r)
	}
}
