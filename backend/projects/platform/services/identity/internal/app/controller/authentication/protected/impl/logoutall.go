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

func (controller *Controller) LogoutAll(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[authdto.EmptyRequest, authdto.RevocationResult]{
		Fallback: errorcode.Internal,
		Service: func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.RevocationResult], error) {
			count, err := controller.service.LogoutAll(ctx)
			if err != nil {
				return corepipeline.Result[authdto.RevocationResult]{}, helpers.Map(err)
			}
			controller.cookies.ClearSession(writer)
			return corepipeline.OK(authdto.RevocationResult{
				Status:       "ALL_SESSIONS_REVOKED",
				RevokedCount: count,
			}), nil
		},
	})
}
