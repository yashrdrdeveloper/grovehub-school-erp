package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
)

func (controller *Controller) Setup(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.SetupRequest, dto.SetupResult](func(ctx context.Context, input dto.SetupRequest) (corepipeline.Result[dto.SetupResult], error) {
		result, err := controller.service.Setup(ctx, controller.cookies.Read(request, cookies.SetupCookie), input.RequestBody)
		if err != nil {
			return corepipeline.Result[dto.SetupResult]{}, helpers.Map(err)
		}
		controller.cookies.ClearGrant(writer, cookies.SetupCookie, cookieconstants.SetupGrantPath)
		return corepipeline.OK(result), nil
	}))
}
