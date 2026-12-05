package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/helpers"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

func (controller *Controller) RevokeSession(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, authdto.SessionRevokedResult](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[authdto.SessionRevokedResult], error) {
		sessionID := request.PathValue(constants.SessionIDPathParam)
		if err := controller.service.RevokeSession(ctx, sessionID); err != nil {
			return corepipeline.Result[authdto.SessionRevokedResult]{}, helpers.Map(err)
		}
		return corepipeline.OK(authdto.SessionRevokedResult{
			SessionID: sessionID,
			Status:    constants.SessionRevoked,
		}), nil
	}))
}
