package impl

import (
	"log/slog"
	"net/http"

	coretelemetry "grovehub/libs/core/telemetry"
	"grovehub/libs/core/utils"
	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/foundation/internal/app/bootstrap"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	controllerimpl "grovehub/services/foundation/internal/app/controller/person/restricted/impl"
	"grovehub/services/foundation/internal/app/routes"
)

type runtime struct {
	logger     *slog.Logger
	controller restricted.PersonController
	client     foundationclient.Client
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (service *runtime) RegisterHTTP(mux *http.ServeMux) {
	if utils.IsNull(mux) {
		return
	}

	routes.RegisterHTTP(mux, controllerimpl.Restrict(service.controller))
	service.logger.Info(
		constants.RegisteredMessage,
		constants.ServiceLogKey, coretelemetry.ServiceFoundation.Name,
		constants.ServiceKeyLogKey, coretelemetry.ServiceFoundation.Key,
	)
}

func (service *runtime) Client() foundationclient.Client {
	return service.client
}

// Infrastructure owns delivery; Foundation has no workers to stop.
func (service *runtime) Close() {}
