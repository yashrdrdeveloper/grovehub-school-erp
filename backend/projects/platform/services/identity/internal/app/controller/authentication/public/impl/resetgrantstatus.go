package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	"net/http"
)

func (controller *Controller) ResetGrantStatus(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(cookies.HeaderCacheControl, cookies.DirectiveNoStore)
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.EmptyRequest, dto.GrantResult]{
		Fallback: definitions.Internal,
		Service: func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.GrantResult], error) {
			result, err := controller.service.InspectProof(ctx, controller.cookies.Read(request, cookies.ResetCookie), authconstants.ResetGrantPurpose)
			if err != nil {
				return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}
