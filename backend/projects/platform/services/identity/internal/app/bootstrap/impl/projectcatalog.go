package impl

import (
	"net/http"

	"grovehub/services/identity/client/projectcatalog"
	controller "grovehub/services/identity/internal/app/controller/projectcatalog/restricted/impl"
)

type projectControllers struct {
	catalog     http.Handler
	activation  http.Handler
	entitlement http.Handler
	provision   http.Handler
}

func (b *builder) newProjectControllers(repositories repositories) projectControllers {
	return projectControllers{
		catalog:     controller.New(repositories.projectCatalog),
		activation:  controller.NewActivation(repositories.projectLifecycle),
		entitlement: controller.NewEntitlement(repositories.projectLifecycle),
		provision:   controller.NewProvision(repositories.projectProvision),
	}
}

func (controllers projectControllers) RegisterHTTP(mux *http.ServeMux) {
	mux.Handle("POST "+projectcatalog.Path, controllers.catalog)
	mux.Handle("POST "+projectcatalog.ActivationPath, controllers.activation)
	mux.Handle("POST "+projectcatalog.EntitlementPath, controllers.entitlement)
	mux.Handle("POST "+projectcatalog.ProvisionPath, controllers.provision)
}
