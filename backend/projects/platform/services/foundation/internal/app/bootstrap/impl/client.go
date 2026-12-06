package impl

import (
	"net/http"

	foundationclient "grovehub/services/foundation/client/person"
	clientimpl "grovehub/services/foundation/internal/app/client/person/impl"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	"grovehub/services/foundation/internal/app/routes"
)

// The in-process client uses the same generated HTTP routes and controller
// validation pipeline as the external restricted routes; it does not open a TCP connection.
func newClient(controller restricted.PersonController) foundationclient.Client {
	internalMux := http.NewServeMux()
	for _, route := range routes.PlatformRoutes(controller) {
		internalMux.Handle(route.Method+" "+route.Pattern, route.Handler)
	}
	return clientimpl.NewPersonClient(internalMux)
}
