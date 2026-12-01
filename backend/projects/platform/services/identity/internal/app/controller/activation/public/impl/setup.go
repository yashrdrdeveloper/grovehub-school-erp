package impl

import (
	"context"

	corehttp "grovehub/libs/core/http"
	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/transport/cookies"
	"net/http"
)

func (controller *Controller) Setup(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.SetupRequest, dto.SetupResult]{
		Decode:             corehttp.DecodeStrictJSON,
		InvalidRequestBody: definitions.InvalidRequest,
		Fallback:           definitions.Internal,
		Service: func(ctx context.Context, input dto.SetupRequest) (corepipeline.Result[dto.SetupResult], error) {
			result, err := controller.service.Setup(ctx, controller.cookies.Read(request, cookies.SetupCookie), input.RequestBody)
			if err != nil {
				return corepipeline.Result[dto.SetupResult]{}, helpers.Map(err)
			}
			controller.cookies.ClearGrant(writer, cookies.SetupCookie, cookies.SetupGrantPath)
			return corepipeline.OK(result), nil
		},
	})
}
