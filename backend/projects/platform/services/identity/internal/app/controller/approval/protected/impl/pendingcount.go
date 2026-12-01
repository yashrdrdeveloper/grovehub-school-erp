package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"net/http"
)

func (controller *Controller) PendingCount(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.CountRequest, dto.Count]{
		Fallback: definitions.Internal,
		Service: func(ctx context.Context, input dto.CountRequest) (corepipeline.Result[dto.Count], error) {
			result, err := controller.service.PendingCount(ctx)
			return corepipeline.OK(dto.Count{Pending: result}), helpers.Map(err)
		},
	})
}
