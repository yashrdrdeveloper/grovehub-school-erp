package impl

import (
	"net/http"

	corehttp "grovehub/libs/core/http"
	controllerhelpers "grovehub/services/integration/internal/app/controller/helpers"
	providerrestricted "grovehub/services/integration/internal/app/controller/provider/restricted"
	providerservice "grovehub/services/integration/internal/app/services/provider"
)

// ProviderController is independent of connections and owns public discovery.
type ProviderController struct {
	service providerservice.ProviderService
}

var _ providerrestricted.ProviderController = (*ProviderController)(nil)

func NewProviderController(service providerservice.ProviderService) providerrestricted.ProviderController {
	return &ProviderController{service: service}
}

func (controller *ProviderController) Providers(writer http.ResponseWriter, request *http.Request) {
	_ = corehttp.WriteSuccess(writer, http.StatusOK, controller.service.Providers(request.Context()))
}

func (controller *ProviderController) Provider(writer http.ResponseWriter, request *http.Request) {
	result, err := controller.service.Provider(request.Context(), request.PathValue("provider"))
	if err != nil {
		controllerhelpers.WriteServiceError(writer, request, err)
		return
	}
	_ = corehttp.WriteSuccess(writer, http.StatusOK, result)
}
