package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

func (controller *Controller) LogoutAll(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, authdto.RevocationResult](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.RevocationResult], error) {
		count, err := controller.service.LogoutAll(ctx)
		if err != nil {
			return corepipeline.Result[authdto.RevocationResult]{}, helpers.Map(err)
		}
		controller.cookies.ClearSession(writer)
		return corepipeline.OK(authdto.RevocationResult{
			Status:       constants.AllSessionsRevoked,
			RevokedCount: count,
		}), nil
	}))
}
