package routes

import (
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/services/identity/internal/app/controller/account/restricted"
	"grovehub/services/identity/internal/app/controller/constants"
)

// RegisterAccountClient mounts only the existing private RequestLine routes.
// Keep these outside @Routes discovery: restricted-only generation already
// emits the protected Account routes with these paths. Both muxes dispatch
// through the same guarded service, not an unguarded repository.
func RegisterAccountClient(mux *http.ServeMux, controller restricted.AccountController) {
	mux.Handle(constants.AccountClientGet, corehttp.ServiceHandler(constants.ServiceName, constants.AccountClientGet, http.HandlerFunc(controller.Get)))
	mux.Handle(constants.AccountClientSearch, corehttp.ServiceHandler(constants.ServiceName, constants.AccountClientSearch, http.HandlerFunc(controller.Search)))
}
