package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/authorization"
	capability "grovehub/services/audit/internal/app/constants/authorization"
	"grovehub/services/audit/internal/app/controller/projectactivity/restricted"
	"grovehub/services/audit/internal/app/controller/projectactivity/restricted/helpers"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity"
)

type Controller struct {
	service  projectactivity.Service
	verifier authorization.Verifier
}

var _ restricted.ProjectActivityController = (*Controller)(nil)

func New(service projectactivity.Service, verifier authorization.Verifier) restricted.ProjectActivityController {
	return &Controller{service: service, verifier: verifier}
}

func (controller *Controller) Write(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, controller.verifier, capability.ProjectActivityWrite, corepipeline.StructConfig[dto.WriteRequest, corepipeline.Empty]{
		Service: func(ctx context.Context, input dto.WriteRequest) (corepipeline.Result[corepipeline.Empty], error) {
			return corepipeline.NoContent(), controller.service.Write(ctx, input.Params.ProjectID, input.RequestBody)
		},
	})
}

func (controller *Controller) Search(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, controller.verifier, capability.ProjectActivityRead, corepipeline.StructConfig[dto.SearchRequest, dto.SearchPage]{
		Service: func(ctx context.Context, input dto.SearchRequest) (corepipeline.Result[dto.SearchPage], error) {
			page, err := controller.service.Search(ctx, input.Params.ProjectID, input.RequestBody)
			return corepipeline.OK(page), err
		},
	})
}
