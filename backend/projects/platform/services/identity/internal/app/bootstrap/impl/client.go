package impl

import (
	"net/http"

	accountclient "grovehub/services/identity/client/account"
	clientimpl "grovehub/services/identity/internal/app/client/account/impl"
	"grovehub/services/identity/internal/app/controller/account/restricted"
	"grovehub/services/identity/internal/app/routes"
)

// Only the two read operations are mounted on this private in-process mux.
// The shared controller retains the guarded account service; no browser auth,
// activation or mutation routes are reachable through this client handler.
func (b *composition) newClient(controller restricted.AccountController) accountclient.Client {
	internalMux := http.NewServeMux()
	routes.RegisterAccountClient(internalMux, controller)
	return clientimpl.NewAccountClient(internalMux)
}
