package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

func (controller *Controller) Logout(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, authdto.StatusResult](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.StatusResult], error) {
		if err := controller.service.Logout(ctx); err != nil {
			return corepipeline.Result[authdto.StatusResult]{}, helpers.Map(err)
		}
		controller.cookies.ClearSession(writer)
		return corepipeline.OK(authdto.StatusResult{Status: constants.LoggedOut}), nil
	}))
}
