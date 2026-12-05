package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (controller *Controller) Cancel(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.VersionRequest, dto.Summary](func(ctx context.Context, input dto.VersionRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.mutations) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		result, err := controller.mutations.Cancel(ctx, input.Params.RequestID, input.RequestBody.Version)
		return corepipeline.OK(controller.mapper.ToSummary(result)), helpers.Map(err)
	}))
}
