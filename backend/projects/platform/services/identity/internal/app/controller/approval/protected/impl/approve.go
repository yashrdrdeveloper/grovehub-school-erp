package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (controller *Controller) Approve(writer http.ResponseWriter, request *http.Request) {
	controller.decide(writer, request, kind.Approve)
}

func (controller *Controller) decide(writer http.ResponseWriter, request *http.Request, decision kind.Decision) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.DecisionRequest, dto.Summary](func(ctx context.Context, input dto.DecisionRequest) (corepipeline.Result[dto.Summary], error) {
		if utils.IsNull(controller.mutations) {
			return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
		}
		result, err := controller.mutations.Decide(ctx, dto.Review{RequestID: input.Params.RequestID, Version: input.RequestBody.Version, Decision: decision, Comment: input.RequestBody.Comment})
		return corepipeline.OK(controller.mapper.ToSummary(result)), helpers.Map(err)
	}))
}
