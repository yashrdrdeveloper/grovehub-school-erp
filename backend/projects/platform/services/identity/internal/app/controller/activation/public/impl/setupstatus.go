package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
	"net/http"
)

func (controller *Controller) SetupStatus(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set(cookies.HeaderCacheControl, cookies.DirectiveNoStore)
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[authdto.EmptyRequest, dto.SetupStatusResult]{
		Fallback: definitions.Internal,
		Service: func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[dto.SetupStatusResult], error) {
			result, err := controller.service.SetupStatus(ctx, controller.cookies.Read(request, cookies.SetupCookie))
			if err != nil {
				return corepipeline.Result[dto.SetupStatusResult]{}, helpers.Map(err)
			}
			return corepipeline.OK(result), nil
		},
	})
}
