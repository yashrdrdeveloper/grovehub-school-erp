package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	errorcode "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"net/http"
)

func (controller *Controller) Reauthenticate(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[authdto.ReauthenticateRequest, authdto.StatusResult]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: errorcode.InvalidRequest,
		Fallback:           errorcode.Internal,
		Service: func(ctx context.Context, input authdto.ReauthenticateRequest) (corepipeline.Result[authdto.StatusResult], error) {
			if err := controller.service.Reauthenticate(ctx, input.RequestBody.Password); err != nil {
				return corepipeline.Result[authdto.StatusResult]{}, helpers.Map(err)
			}
			return corepipeline.OK(authdto.StatusResult{Status: "REAUTHENTICATED"}), nil
		},
	})
}
