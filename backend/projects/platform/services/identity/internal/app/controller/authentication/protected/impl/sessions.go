package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

func (controller *Controller) Sessions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, authdto.SessionsResult](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.SessionsResult], error) {
		result, err := controller.service.ListSessions(ctx)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
