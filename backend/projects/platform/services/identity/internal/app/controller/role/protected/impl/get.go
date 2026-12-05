package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/role"
)

func (controller *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Detail](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Detail], error) {
		result, err := controller.service.Get(ctx, input.Params.RoleID)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
