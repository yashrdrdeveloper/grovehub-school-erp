package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	"net/http"
)

func (controller *Controller) Preview(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.PreviewRequest, dto.Preview]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		InvalidParams:      definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.PreviewRequest) (corepipeline.Result[dto.Preview], error) {
			result, err := controller.service.Preview(ctx, input.Params.AccountID, input.RequestBody)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
