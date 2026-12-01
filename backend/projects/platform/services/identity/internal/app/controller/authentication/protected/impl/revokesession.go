package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	errorcode "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"net/http"
)

func (controller *Controller) RevokeSession(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[authdto.EmptyRequest, authdto.SessionRevokedResult]{
		Fallback: errorcode.Internal,
		Service: func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.SessionRevokedResult], error) {
			sessionID := request.PathValue("sessionId")
			if err := controller.service.RevokeSession(ctx, sessionID); err != nil {
				return corepipeline.Result[authdto.SessionRevokedResult]{}, helpers.Map(err)
			}
			return corepipeline.OK(authdto.SessionRevokedResult{
				SessionID: sessionID,
				Status:    "REVOKED",
			}), nil
		},
	})
}
