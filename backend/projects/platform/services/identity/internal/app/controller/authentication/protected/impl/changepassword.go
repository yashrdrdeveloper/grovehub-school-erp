package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

func (controller *Controller) ChangePassword(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[authdto.ChangePasswordRequest, authdto.StatusResult](func(ctx context.Context, input authdto.ChangePasswordRequest) (corepipeline.Result[authdto.StatusResult], error) {
		if err := controller.service.ChangePassword(ctx, input.RequestBody.NewPassword); err != nil {
			return corepipeline.Result[authdto.StatusResult]{}, helpers.Map(err)
		}
		controller.cookies.ClearSession(writer)
		return corepipeline.OK(authdto.StatusResult{
			Status:          constants.PasswordChanged,
			SessionsRevoked: true,
		}), nil
	}))
}
