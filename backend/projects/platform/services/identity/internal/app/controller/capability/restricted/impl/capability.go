package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	protected "grovehub/services/identity/internal/app/controller/capability/restricted"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/capability"
	"grovehub/services/identity/internal/app/services/capability"
)

func (controller *Controller) Catalog(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(constants.CacheControl, constants.NoStore)
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.Catalog](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.Catalog], error) {
		result, err := controller.service.Catalog(ctx)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

type Controller struct {
	service capability.Service
}

var _ protected.CapabilityController = (*Controller)(nil)

func New(service capability.Service) protected.CapabilityController {
	return &Controller{service: service}
}

func (controller *Controller) Discover(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(constants.CacheControl, constants.NoStore)
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.Discovery](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.Discovery], error) {
		result, err := controller.service.Discover(ctx)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
