package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/role"
	"net/http"
)

func (controller *Controller) CreateDraft(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.CreateRequest, dto.Detail]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.CreateRequest) (corepipeline.Result[dto.Detail], error) {
			result, err := controller.service.CreateDraft(ctx, input.RequestBody)
			return corepipeline.Created(result), helpers.Map(err)
		},
	})
}
