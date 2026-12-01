package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	"net/http"
)

func (controller *Controller) Resend(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.GetRequest, map[string]any]{
		InvalidParams: definitions.InvalidRequest,
		Fallback:      definitions.Internal,
		Service: func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[map[string]any], error) {
			err := controller.service.Resend(ctx, input.Params.AccountID)
			return corepipeline.Result[map[string]any]{
				StatusCode: http.StatusAccepted,
				Data: map[string]any{
					"accountId":        input.Params.AccountID,
					"invitationStatus": "QUEUED",
				},
			}, helpers.Map(err)
		},
	})
}
