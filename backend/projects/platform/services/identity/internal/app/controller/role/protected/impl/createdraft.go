package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/role"
)

func (controller *Controller) CreateDraft(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.CreateRequest, dto.Detail](func(ctx context.Context, input dto.CreateRequest) (corepipeline.Result[dto.Detail], error) {
		result, err := controller.service.CreateDraft(ctx, input.RequestBody)
		return corepipeline.Created(result), helpers.Map(err)
	}))
}
