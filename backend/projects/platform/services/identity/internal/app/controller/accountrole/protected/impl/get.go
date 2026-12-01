package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	definitions "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	"net/http"
)

func (controller *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, corepipeline.StructConfig[dto.GetRequest, dto.Assignment]{
		InvalidParams: definitions.InvalidRequest,
		Fallback:      definitions.Internal,
		Service: func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Assignment], error) {
			result, err := controller.service.Get(ctx, input.Params.AccountID)
			return corepipeline.OK(dto.Assignment{AccountID: result.AccountID, Status: result.Status, Version: result.Version, PrimaryRoleID: result.PrimaryRoleID, SecondaryRoleIDs: result.SecondaryRoleIDs}), helpers.Map(err)
		},
	})
}
