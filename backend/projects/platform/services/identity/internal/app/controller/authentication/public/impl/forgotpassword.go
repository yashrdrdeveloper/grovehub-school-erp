package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
)

func (controller *Controller) ForgotPassword(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.ForgotPasswordRequest, dto.AcceptedResult](func(ctx context.Context, input dto.ForgotPasswordRequest) (corepipeline.Result[dto.AcceptedResult], error) {
		// A public recovery request must not reveal account eligibility.
		_ = controller.service.Forgot(ctx, input.RequestBody.Email)
		return corepipeline.Result[dto.AcceptedResult]{
			StatusCode: http.StatusAccepted,
			Data:       dto.AcceptedResult{Accepted: true, Delivery: constants.RecoveryDeliveryEmail},
		}, nil
	}))
}
