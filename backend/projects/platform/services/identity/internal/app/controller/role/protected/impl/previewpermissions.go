package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/role"
)

func (controller *Controller) PreviewPermissions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.PreviewRequest, dto.PermissionPreview](func(ctx context.Context, input dto.PreviewRequest) (corepipeline.Result[dto.PermissionPreview], error) {
		result, err := controller.service.PreviewPermissions(ctx, input.Params.RoleID, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
