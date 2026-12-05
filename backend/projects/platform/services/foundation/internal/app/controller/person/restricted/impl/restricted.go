package impl

import (
	"net/http"

	capability "grovehub/services/foundation/internal/app/constants/authorization"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	"grovehub/services/foundation/internal/app/controller/person/restricted/helpers"
)

// Restrict is the external HTTP boundary for platform-global person records.
// The private in-process client intentionally uses a separate controller mux.
func Restrict(next restricted.PersonController) restricted.PersonController {
	return &restrictedController{next: next}
}

type restrictedController struct {
	next restricted.PersonController
}

var _ restricted.PersonController = (*restrictedController)(nil)

func (c *restrictedController) Create(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonCreate) {
		c.next.Create(w, r)
	}
}

func (c *restrictedController) Resolve(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonResolve) {
		c.next.Resolve(w, r)
	}
}

func (c *restrictedController) GetByGID(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonGet) {
		c.next.GetByGID(w, r)
	}
}

func (c *restrictedController) Update(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonUpdate) {
		c.next.Update(w, r)
	}
}

func (c *restrictedController) Search(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonSearch) {
		c.next.Search(w, r)
	}
}

func (c *restrictedController) Deactivate(w http.ResponseWriter, r *http.Request) {
	if helpers.Allow(w, r, c.next, capability.PersonDeactivate) {
		c.next.Deactivate(w, r)
	}
}
