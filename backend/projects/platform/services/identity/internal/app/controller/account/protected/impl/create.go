package impl

import (
	"context"
	"net/http"

	headercontext "grovehub/libs/core/headercontext"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
)

func (controller *Controller) Create(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.CreateRequest, dto.CreateResult](func(ctx context.Context, input dto.CreateRequest) (corepipeline.Result[dto.CreateResult], error) {
		result, err := controller.service.Create(ctx, input.RequestBody, headercontext.IdempotencyKey(ctx))
		return corepipeline.Created(result), helpers.Map(err)
	}))
}
