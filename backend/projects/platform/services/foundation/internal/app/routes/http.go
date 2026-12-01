package routes

import (
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
)

// RegisterHTTP composes Foundation's generated, traced route registrations.
// @Routes /foundation
func RegisterHTTP(mux *http.ServeMux, personController restricted.PersonController) {
	if utils.IsNotNull(mux) && utils.IsNotNull(personController) {
		registerRestrictedPersonRoutes(mux, personController)
	}
}
