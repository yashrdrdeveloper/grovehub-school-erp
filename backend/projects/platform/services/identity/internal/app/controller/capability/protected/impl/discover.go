package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	dto "grovehub/services/identity/internal/app/dto/capability"
	"net/http"
)

func (controller *Controller) Discover(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Cache-Control", "no-store")
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[authdto.EmptyRequest, dto.Discovery]{
		Fallback: definitions.Internal,
		Service: func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[dto.Discovery], error) {
			result, err := controller.service.Discover(ctx)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
