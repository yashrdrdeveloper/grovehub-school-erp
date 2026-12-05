package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
)

func (controller *Controller) Preview(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.PreviewRequest, dto.Preview](func(ctx context.Context, input dto.PreviewRequest) (corepipeline.Result[dto.Preview], error) {
		result, err := controller.service.Preview(ctx, input.Params.AccountID, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
