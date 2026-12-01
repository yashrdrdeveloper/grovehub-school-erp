package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	"net/http"
)

func (controller *Controller) ResetPassword(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.ResetPasswordRequest, dto.StatusResult]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.ResetPasswordRequest) (corepipeline.Result[dto.StatusResult], error) {
			if err := controller.service.ResetPassword(ctx, controller.cookies.Read(request, cookies.ResetCookie), input.RequestBody.NewPassword); err != nil {
				return corepipeline.Result[dto.StatusResult]{}, helpers.Map(err)
			}
			controller.cookies.ClearGrant(writer, cookies.ResetCookie, cookies.ResetGrantPath)
			return corepipeline.OK(dto.StatusResult{Status: "PASSWORD_RESET", SessionsRevoked: true}), nil
		},
	})
}
