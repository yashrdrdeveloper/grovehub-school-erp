package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/role"
)

func (controller *Controller) Permissions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.PermissionSet](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.PermissionSet], error) {
		result, err := controller.service.Permissions(ctx, input.Params.RoleID)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
