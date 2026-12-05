package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/transport/cookies"
)

func (controller *Controller) Refresh(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[dto.EmptyRequest, dto.RefreshResult](func(ctx context.Context, _ dto.EmptyRequest) (corepipeline.Result[dto.RefreshResult], error) {
		result, err := controller.service.Refresh(ctx, controller.cookies.Read(request, cookies.RefreshCookie))
		if err != nil {
			return corepipeline.Result[dto.RefreshResult]{}, helpers.Map(err)
		}
		controller.cookies.Issue(writer, result.Cookies.Access, result.Cookies.Refresh, "")
		return corepipeline.OK(result.Data), nil
	}))
}
