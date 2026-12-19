package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/services/identity/internal/app/controller/helpers"
	protected "grovehub/services/identity/internal/app/controller/role/restricted"
	dto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/services/role"
)

func (controller *Controller) CreateDraft(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.CreateRequest, dto.Detail](func(ctx context.Context, input dto.CreateRequest) (corepipeline.Result[dto.Detail], error) {
		result, err := controller.service.CreateDraft(ctx, input.RequestBody)
		return corepipeline.Created(result), helpers.Map(err)
	}))
}

type Controller struct {
	service role.Service
}

var _ protected.RoleController = (*Controller)(nil)

func New(service role.Service) protected.RoleController {
	return &Controller{service: service}
}

func (controller *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.Detail](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Detail], error) {
		result, err := controller.service.Get(ctx, input.Params.RoleID)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) Permissions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsConfig[dto.GetRequest, dto.PermissionSet](func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.PermissionSet], error) {
		result, err := controller.service.Permissions(ctx, input.Params.RoleID)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) PreviewPermissions(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.PreviewRequest, dto.PermissionPreview](func(ctx context.Context, input dto.PreviewRequest) (corepipeline.Result[dto.PermissionPreview], error) {
		result, err := controller.service.PreviewPermissions(ctx, input.Params.RoleID, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) Search(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.BodyConfig[dto.SearchRequest, coresearch.Result[dto.Detail]](func(ctx context.Context, input dto.SearchRequest) (corepipeline.Result[coresearch.Result[dto.Detail]], error) {
		result, err := controller.service.Search(ctx, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}

func (controller *Controller) UpdateMetadata(writer http.ResponseWriter, request *http.Request) {
	corepipeline.RunStruct(writer, request, helpers.ParamsBodyConfig[dto.UpdateRequest, dto.Detail](func(ctx context.Context, input dto.UpdateRequest) (corepipeline.Result[dto.Detail], error) {
		result, err := controller.service.UpdateMetadata(ctx, input.Params.RoleID, input.RequestBody)
		return corepipeline.OK(result), helpers.Map(err)
	}))
}
