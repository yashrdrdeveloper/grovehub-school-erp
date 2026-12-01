package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/transport/cookies"
	"net/http"
)

func (controller *Controller) Login(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.LoginRequest, dto.LoginResult]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.LoginRequest) (corepipeline.Result[dto.LoginResult], error) {
			result, err := controller.service.Login(ctx, input.RequestBody, request.UserAgent())
			if err != nil {
				return corepipeline.Result[dto.LoginResult]{}, helpers.Map(err)
			}
			csrf, err := secrets.NewSecret(32)
			if err != nil {
				return corepipeline.Result[dto.LoginResult]{}, helpers.Map(err)
			}
			controller.cookies.Issue(writer, result.Cookies.Access, result.Cookies.Refresh, csrf)
			return corepipeline.OK(result.Data), nil
		},
	})
}
