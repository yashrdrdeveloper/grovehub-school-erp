package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	cookieconstants "grovehub/services/identity/internal/app/transport/cookies/constants"
)

func (controller *Controller) SetupStatus(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(cookieconstants.HeaderCacheControl, cookieconstants.DirectiveNoStore)
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, dto.SetupStatusResult](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[dto.SetupStatusResult], error) {
		result, err := controller.service.SetupStatus(ctx, controller.cookies.Read(request, cookies.SetupCookie))
		if err != nil {
			return corepipeline.Result[dto.SetupStatusResult]{}, helpers.Map(err)
		}
		return corepipeline.OK(result), nil
	}))
}
