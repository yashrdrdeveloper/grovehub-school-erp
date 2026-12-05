package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/role"
)

func (controller *Controller) UpdateMetadata(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.UpdateRequest, dto.Detail](func(ctx context.Context, input dto.UpdateRequest) (corepipeline.Result[dto.Detail], error) {
		result, err := controller.service.UpdateMetadata(ctx, input.Params.RoleID, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
