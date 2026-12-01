package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	errorcode "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	"net/http"
)

func (controller *Controller) ChangePassword(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[authdto.ChangePasswordRequest, authdto.StatusResult]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: errorcode.InvalidRequest,
		Fallback:           errorcode.Internal,
		Service: func(ctx context.Context, input authdto.ChangePasswordRequest) (corepipeline.Result[authdto.StatusResult], error) {
			if err := controller.service.ChangePassword(ctx, input.RequestBody.NewPassword); err != nil {
				return corepipeline.Result[authdto.StatusResult]{}, helpers.Map(err)
			}
			controller.cookies.ClearSession(writer)
			return corepipeline.OK(authdto.StatusResult{
				Status:          "PASSWORD_CHANGED",
				SessionsRevoked: true,
			}), nil
		},
	})
}
