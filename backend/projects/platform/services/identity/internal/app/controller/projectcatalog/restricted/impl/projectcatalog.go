package impl

import (
	"net/http"

	"grovehub/services/identity/client/projectcatalog"
)

func New(client projectcatalog.Client) http.Handler {
	return catalogHandler(projectcatalog.Path, projectcatalog.Capability, client, func(r *http.Request, request projectcatalog.Request) (projectcatalog.Result, error) {
		return client.Register(r.Context(), request)
	})
}
