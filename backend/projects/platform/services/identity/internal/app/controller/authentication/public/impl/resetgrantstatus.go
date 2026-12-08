package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
)

func (controller *Controller) ResetGrantStatus(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(cookieconstants.HeaderCacheControl, cookieconstants.DirectiveNoStore)
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.GrantResult](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.GrantResult], error) {
		result, err := controller.service.InspectProof(ctx, controller.cookies.Read(request, cookies.ResetCookie), authconstants.ResetGrantPurpose)
		if err != nil {
			return corepipeline.Result[dto.GrantResult]{}, helpers.Map(err)
		}
		return corepipeline.OK(result), nil
	}))
}
