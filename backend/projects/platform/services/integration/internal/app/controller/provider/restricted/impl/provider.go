package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	controllerhelpers "grovehub/services/integration/internal/app/controller/helpers"
	"grovehub/services/integration/internal/app/controller/provider/restricted"
	providerdto "grovehub/services/integration/internal/app/dto/provider"
	providerdescriptor "grovehub/services/integration/internal/app/providers/dto"
	providerservice "grovehub/services/integration/internal/app/services/provider"
)

// ProviderController owns provider discovery independently of connections.
type ProviderController struct {
	service providerservice.ProviderService
}

var _ restricted.ProviderController = (*ProviderController)(nil)

func NewProviderController(service providerservice.ProviderService) restricted.ProviderController {
	return &ProviderController{service: service}
}

func (controller *ProviderController) Provider(writer http.ResponseWriter, request *http.Request) {
	controllerhelpers.RunStruct(writer, request, corepipeline.StructConfig[providerdto.GetRequest, providerdto.ProviderDetails]{
		Service: func(ctx context.Context, input providerdto.GetRequest) (corepipeline.Result[providerdto.ProviderDetails], error) {
			result, err := controller.service.Provider(ctx, input.Params.Provider)
			if err != nil {
				return corepipeline.Result[providerdto.ProviderDetails]{}, controllerhelpers.MapServiceError(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}

func (controller *ProviderController) Providers(writer http.ResponseWriter, request *http.Request) {
	controllerhelpers.RunStruct(writer, request, corepipeline.StructConfig[providerdto.ListRequest, []providerdescriptor.Descriptor]{
		Service: func(ctx context.Context, _ providerdto.ListRequest) (corepipeline.Result[[]providerdescriptor.Descriptor], error) {
			return corepipeline.OK(controller.service.Providers(ctx)), nil
		},
	})
}
