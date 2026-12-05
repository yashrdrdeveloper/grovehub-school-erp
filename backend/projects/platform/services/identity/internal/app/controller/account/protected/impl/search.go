package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/account"
)

func (controller *Controller) Search(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.SearchRequest, coresearch.Result[dto.Account]](func(ctx context.Context, input dto.SearchRequest) (corepipeline.Result[coresearch.Result[dto.Account]], error) {
		result, err := controller.service.Search(ctx, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
