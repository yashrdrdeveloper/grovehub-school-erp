package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
)

func (controller *Controller) Login(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.LoginRequest, dto.LoginResult](func(ctx context.Context, input dto.LoginRequest) (corepipeline.Result[dto.LoginResult], error) {
		result, err := controller.service.Login(ctx, input.RequestBody, request.UserAgent())
		if err != nil {
			return corepipeline.Result[dto.LoginResult]{}, helpers.Map(err)
		}
		csrf, err := secrets.NewSecret(constants.CSRFSecretBytes)
		if err != nil {
			return corepipeline.Result[dto.LoginResult]{}, helpers.Map(err)
		}
		controller.cookies.Issue(writer, result.Cookies.Access, result.Cookies.Refresh, csrf)
		return corepipeline.OK(result.Data), nil
	}))
}
