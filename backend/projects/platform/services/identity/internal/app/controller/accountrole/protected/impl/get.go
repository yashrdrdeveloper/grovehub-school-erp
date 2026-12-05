package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
)

func (controller *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Assignment](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Assignment], error) {
		result, err := controller.service.Get(ctx, input.Params.AccountID)
		return corepipeline.OK(dto.Assignment{AccountID: result.AccountID, Status: result.Status, Version: result.Version, PrimaryRoleID: result.PrimaryRoleID, SecondaryRoleIDs: result.SecondaryRoleIDs}), helpers.Map(err)
	}))
}
