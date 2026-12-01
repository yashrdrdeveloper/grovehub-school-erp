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

func (controller *Controller) UpdateMetadata(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.UpdateRequest, dto.Detail]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		InvalidParams:      definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.UpdateRequest) (corepipeline.Result[dto.Detail], error) {
			result, err := controller.service.UpdateMetadata(ctx, input.Params.RoleID, input.RequestBody)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
