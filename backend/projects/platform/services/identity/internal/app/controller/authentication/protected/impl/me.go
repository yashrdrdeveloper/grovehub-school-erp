package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	errorcode "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"net/http"
)

func (controller *Controller) Me(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[authdto.EmptyRequest, accountdto.Account]{
		Fallback: errorcode.Internal,
		Service: func(ctx context.Context, _ authdto.EmptyRequest) (corepipeline.Result[accountdto.Account], error) {
			account, err := controller.service.Me(ctx)
			return corepipeline.OK(account), helpers.Map(err)
		},
	})
}
