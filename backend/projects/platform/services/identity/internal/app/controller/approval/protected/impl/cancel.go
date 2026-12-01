package impl

import (
	"context"

	"net/http"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (controller *Controller) Cancel(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.VersionRequest, dto.Summary]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		InvalidParams:      definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.VersionRequest) (corepipeline.Result[dto.Summary], error) {
			if controller.mutations == nil {
				return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
			}
			result, err := controller.mutations.Cancel(ctx, input.Params.RequestID, input.RequestBody.Version)
			return corepipeline.OK(approvalmapper.ToSummary(result)), helpers.Map(err)
		},
	})
}
