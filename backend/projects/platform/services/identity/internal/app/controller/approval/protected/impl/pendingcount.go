package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
)

func (controller *Controller) PendingCount(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.CountRequest, dto.Count](func(ctx context.Context, input dto.CountRequest) (corepipeline.Result[dto.Count], error) {
		result, err := controller.service.PendingCount(ctx)
		return corepipeline.OK(dto.Count{Pending: result}), helpers.Map(err)
	}))
}
