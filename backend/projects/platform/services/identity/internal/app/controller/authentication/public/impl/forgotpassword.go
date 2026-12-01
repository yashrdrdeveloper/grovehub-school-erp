package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"net/http"
)

func (controller *Controller) ForgotPassword(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.ForgotPasswordRequest, dto.AcceptedResult]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.ForgotPasswordRequest) (corepipeline.Result[dto.AcceptedResult], error) {
			// A public recovery request must not reveal account eligibility.
			_ = controller.service.Forgot(ctx, input.RequestBody.Email)
			return corepipeline.Result[dto.AcceptedResult]{
				StatusCode: http.StatusAccepted,
				Data:       dto.AcceptedResult{Accepted: true, Delivery: "EMAIL"},
			}, nil
		},
	})
}
