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

func (controller *Controller) SubmitLifecycle(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.LifecycleRequest, dto.Summary](func(ctx context.Context, input dto.LifecycleRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.mutations) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		input.RequestBody.IdempotencyKey = headercontext.IdempotencyKey(ctx)
		result, err := controller.mutations.CreateLifecycle(ctx, input.RequestBody)
		return corepipeline.Created(controller.mapper.ToSummary(result)), helpers.Map(err)
	}))
}
