package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
)

func (controller *Controller) Update(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.UpdateRequest, dto.Account](func(ctx context.Context, input dto.UpdateRequest) (corepipeline.Result[dto.Account], error) {
		result, err := controller.service.Update(ctx, input.Params.AccountID, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
