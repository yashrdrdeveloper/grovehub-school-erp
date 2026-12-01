package impl

import (
	"context"

	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
)

func (controller *Controller) Resend(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.GetRequest, dto.ResendResult]{
		InvalidParams: definitions.InvalidRequest,
		Fallback:      definitions.Internal,
		Service: func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.ResendResult], error) {
			err := controller.service.Resend(ctx, input.Params.AccountID)
			return corepipeline.Result[dto.ResendResult]{
				StatusCode: http.StatusAccepted,
				Data: dto.ResendResult{
					AccountID:        input.Params.AccountID,
					InvitationStatus: constants.InvitationQueued,
				},
			}, helpers.Map(err)
		},
	})
}
