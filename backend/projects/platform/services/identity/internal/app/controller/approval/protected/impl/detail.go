package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
)

func (controller *Controller) Detail(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Detail](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Detail], error) {
		result, err := controller.service.Detail(ctx, input.Params.RequestID)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
