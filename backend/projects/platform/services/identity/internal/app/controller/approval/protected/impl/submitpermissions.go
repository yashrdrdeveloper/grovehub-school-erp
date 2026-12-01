package impl

import (
	"context"

	"net/http"

	headercontext "grovehub/libs/core/headercontext"
	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/approval"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	"grovehub/services/identity/internal/app/services/authorization"
)

func (controller *Controller) SubmitPermissions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.PermissionRequest, dto.Summary]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.PermissionRequest) (corepipeline.Result[dto.Summary], error) {
			if controller.mutations == nil {
				return corepipeline.Result[dto.Summary]{}, helpers.Map(authorization.ErrUnavailable)
			}
			input.RequestBody.IdempotencyKey = headercontext.IdempotencyKey(ctx)
			result, err := controller.mutations.CreatePermissions(ctx, input.RequestBody)
			return corepipeline.Created(approvalmapper.ToSummary(result)), helpers.Map(err)
		},
	})
}
