package impl

import (
	"net/http"

	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/controller/projectcatalog/restricted"
)

type Controller struct {
	catalog     projectcatalog.Client
	lifecycle   projectcatalog.Lifecycle
	provisioner projectcatalog.Provisioner
}

var _ restricted.ProjectCatalogController = (*Controller)(nil)

func New(catalog projectcatalog.Client, lifecycle projectcatalog.Lifecycle, provisioner projectcatalog.Provisioner) restricted.ProjectCatalogController {
	return &Controller{catalog: catalog, lifecycle: lifecycle, provisioner: provisioner}
}

func (controller *Controller) Register(w http.ResponseWriter, r *http.Request) {
	catalogHandler(w, r, projectcatalog.Path, projectcatalog.Capability, controller.catalog, func(r *http.Request, request projectcatalog.Request) (projectcatalog.Result, error) {
		return controller.catalog.Register(r.Context(), request)
	})
}
