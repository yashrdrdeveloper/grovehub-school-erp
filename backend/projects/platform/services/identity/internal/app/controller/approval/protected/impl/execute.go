package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	approvalhelpers "grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/authorization"
	"net/http"
)

func (controller *Controller) Execute(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.VersionRequest, dto.Summary]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		InvalidParams:      definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.VersionRequest) (corepipeline.Result[dto.Summary], error) {
			if controller.executor == nil {
				return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
			}
			result, err := controller.executor.Execute(ctx, input.Params.RequestID, input.RequestBody.Version)
			return corepipeline.OK(approvalhelpers.ToSummary(result)), helpers.Map(err)
		},
	})
}
