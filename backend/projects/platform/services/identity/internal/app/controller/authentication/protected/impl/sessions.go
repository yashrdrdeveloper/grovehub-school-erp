package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	errorcode "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"net/http"
)

func (controller *Controller) Sessions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[authdto.EmptyRequest, authdto.SessionsResult]{
		Fallback: errorcode.Internal,
		Service: func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.SessionsResult], error) {
			result, err := controller.service.ListSessions(ctx)
			return corepipeline.OK(result), helpers.Map(err)
		},
	})
}
