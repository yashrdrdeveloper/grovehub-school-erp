package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	"net/http"
)

func (controller *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.GetRequest, dto.Account]{
		InvalidParams: definitions.InvalidRequest,
		Fallback:      definitions.Internal,
		Service: func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Account], error) {
			result, err := controller.service.Get(ctx, input.Params.AccountID)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
