package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
)

func (controller *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Assignment](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Assignment], error) {
		result, err := controller.service.Get(ctx, input.Params.AccountID)
		return corepipeline.OK(controller.mapper.ToAssignment(result)), helpers.Map(err)
	}))
}
