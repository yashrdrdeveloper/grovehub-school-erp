package impl

import (
	"context"

	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (controller *Controller) Roles(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.RolesRequest, []dto.Role]{
		Fallback: definitions.Internal,
		Service: func(ctx context.Context, input dto.RolesRequest) (corepipeline.Result[[]dto.Role], error) {
			if utils.IsNull(controller.catalog) {
				return corepipeline.Result[[]dto.Role]{}, helpers.Map(authorization.ErrUnavailable)
			}
			result, err := controller.catalog.Execute(ctx)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
