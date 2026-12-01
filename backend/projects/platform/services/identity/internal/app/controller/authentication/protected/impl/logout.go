package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	errorcode "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	"net/http"
)

func (controller *Controller) Logout(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[authdto.EmptyRequest, authdto.StatusResult]{
		Fallback: errorcode.Internal,
		Service: func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.StatusResult], error) {
			if err := controller.service.Logout(ctx); err != nil {
				return corepipeline.Result[authdto.StatusResult]{}, helpers.Map(err)
			}
			controller.cookies.ClearSession(writer)
			return corepipeline.OK(authdto.StatusResult{Status: "LOGGED_OUT"}), nil
		},
	})
}
