package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"net/http"
)

func (controller *Controller) History(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.SearchRequest, coresearch.Result[dto.Summary]]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.SearchRequest) (corepipeline.Result[coresearch.Result[dto.Summary]], error) {
			result, err := controller.service.History(ctx, input.RequestBody)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
