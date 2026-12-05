package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	dto "grovehub/services/identity/internal/app/dto/capability"
)

func (controller *Controller) Discover(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(constants.CacheControl, constants.NoStore)
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, dto.Discovery](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[dto.Discovery], error) {
		result, err := controller.service.Discover(ctx)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
