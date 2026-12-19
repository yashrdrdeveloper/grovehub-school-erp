package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	protected "grovehub/services/identity/internal/app/controller/accountrole/restricted"
	"grovehub/services/identity/internal/app/controller/helpers"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	accountrolemapper "grovehub/services/identity/internal/app/mappers/accountrole"
	"grovehub/services/identity/internal/app/services/accountrole"
)

type Controller struct {
	service accountrole.Service
	mapper  accountrolemapper.Mapper
}

var _ protected.AccountRoleController = (*Controller)(nil)

func New(service accountrole.Service, mapper accountrolemapper.Mapper) protected.AccountRoleController {
	return &Controller{service: service, mapper: mapper}
}

func (controller *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Assignment](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Assignment], error) {
		result, err := controller.service.Get(ctx, input.Params.AccountID)
		if err != nil {
			return corepipeline.Result[dto.Assignment]{}, helpers.Map(err)
		}
		return corepipeline.OK(controller.mapper.ToAssignment(result)), nil
	}))
}

func (controller *Controller) Preview(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.PreviewRequest, dto.Preview](func(ctx context.Context, input dto.PreviewRequest) (corepipeline.Result[dto.Preview], error) {
		result, err := controller.service.Preview(ctx, input.Params.AccountID, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
