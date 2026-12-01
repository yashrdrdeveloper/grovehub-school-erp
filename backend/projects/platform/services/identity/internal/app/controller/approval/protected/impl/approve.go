package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	kind "grovehub/services/identity/internal/app/constants/approval"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	approvalhelpers "grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/authorization"
	"net/http"
)

func (controller *Controller) Approve(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.DecisionRequest, dto.Summary]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		InvalidParams:      definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.DecisionRequest) (corepipeline.Result[dto.Summary], error) {
			if controller.mutations == nil {
				return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
			}
			result, err := controller.mutations.Decide(ctx, dto.Review{RequestID: input.Params.RequestID, Version: input.RequestBody.Version, Decision: kind.Approve, Comment: input.RequestBody.Comment})
			return corepipeline.OK(approvalhelpers.ToSummary(result)), helpers.Map(err)
		},
	})
}
