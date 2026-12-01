package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	"net/http"
)

func (controller *Controller) Update(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.UpdateRequest, dto.Account]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidParams:      definitions.InvalidRequest,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.UpdateRequest) (corepipeline.Result[dto.Account], error) {
			result, err := controller.service.Update(ctx, input.Params.AccountID, input.RequestBody)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
