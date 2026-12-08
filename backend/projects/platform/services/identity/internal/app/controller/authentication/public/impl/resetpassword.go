package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
)

func (controller *Controller) ResetPassword(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.ResetPasswordRequest, dto.StatusResult](func(ctx context.Context, input dto.ResetPasswordRequest) (corepipeline.Result[dto.StatusResult], error) {
		if err := controller.service.ResetPassword(ctx, controller.cookies.Read(request, cookies.ResetCookie), input.RequestBody.NewPassword); err != nil {
			return corepipeline.Result[dto.StatusResult]{}, helpers.Map(err)
		}
		controller.cookies.ClearGrant(writer, cookies.ResetCookie, cookieconstants.ResetGrantPath)
		return corepipeline.OK(dto.StatusResult{Status: constants.PasswordReset, SessionsRevoked: true}), nil
	}))
}
