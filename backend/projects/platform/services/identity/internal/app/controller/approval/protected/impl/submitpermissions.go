package impl

import (
	"context"
	"net/http"

	headercontext "grovehub/libs/core/headercontext"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (controller *Controller) SubmitPermissions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.PermissionRequest, dto.Summary](func(ctx context.Context, input dto.PermissionRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.mutations) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		input.RequestBody.IdempotencyKey = headercontext.IdempotencyKey(ctx)
		result, err := controller.mutations.CreatePermissions(ctx, input.RequestBody)
		return corepipeline.Created(controller.mapper.ToSummary(result)), helpers.Map(err)
	}))
}
