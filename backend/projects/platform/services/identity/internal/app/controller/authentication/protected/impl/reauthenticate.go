package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

func (controller *Controller) Reauthenticate(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[authdto.ReauthenticateRequest, authdto.StatusResult](func(ctx context.Context, input authdto.ReauthenticateRequest) (corepipeline.Result[authdto.StatusResult], error) {
		if err := controller.service.Reauthenticate(ctx, input.RequestBody.Password); err != nil {
			return corepipeline.Result[authdto.StatusResult]{}, helpers.Map(err)
		}
		return corepipeline.OK(authdto.StatusResult{Status: constants.Reauthenticated}), nil
	}))
}
