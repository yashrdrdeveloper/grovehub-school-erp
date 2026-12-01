package impl

import (
	"context"

	headercontext "grovehub/libs/core/headercontext"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	"net/http"
)

func (controller *Controller) Create(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.CreateRequest, dto.CreateResult]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.CreateRequest) (corepipeline.Result[dto.CreateResult], error) {
			result, err := controller.service.Create(ctx, input.RequestBody, headercontext.IdempotencyKey(ctx))
			return corepipeline.Created(result), helpers.Map(err)
		},
	})
}
