package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

func (controller *Controller) Me(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.EmptyConfig[authdto.EmptyRequest, accountdto.Account](func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[accountdto.Account], error) {
		account, err := controller.service.Me(ctx)
		return corepipeline.OK(account), helpers.Map(err)
	}))
}
