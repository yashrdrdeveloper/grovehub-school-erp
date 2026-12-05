package impl

import (
	"context"
	"net/http"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/authorization"
	capability "grovehub/services/audit/internal/app/constants/authorization"
	"grovehub/services/audit/internal/app/controller/receipt/restricted"
	"grovehub/services/audit/internal/app/controller/receipt/restricted/helpers"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/services/receipt"
)

type Controller struct {
	service  receipt.Service
	verifier authorization.Verifier
}

var _ restricted.ReceiptController = (*Controller)(nil)

func New(service receipt.Service, verifier authorization.Verifier) restricted.ReceiptController {
	return &Controller{service: service, verifier: verifier}
}

func (controller *Controller) Write(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, controller.verifier, capability.ReceiptWrite, corepipeline.StructConfig[dto.WriteRequest, corepipeline.Empty]{
		Service: func(ctx context.Context, input dto.WriteRequest) (corepipeline.Result[corepipeline.Empty], error) {
			return corepipeline.NoContent(), controller.service.Write(ctx, helpers.Target(input.Params.ProjectID, input.Params.TenantID), input.RequestBody)
		},
	})
}

func (controller *Controller) Get(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, controller.verifier, capability.ReceiptRead, corepipeline.StructConfig[dto.GetRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.GetRequest) (corepipeline.Result[dto.Response], error) {
			value, err := controller.service.Get(ctx, helpers.Target(input.Params.ProjectID, input.Params.TenantID), input.Params.ExecutionID)
			return corepipeline.OK(value), err
		},
	})
}

func (controller *Controller) Search(writer http.ResponseWriter, request *http.Request) {
	helpers.Run(writer, request, controller.verifier, capability.ReceiptRead, corepipeline.StructConfig[dto.SearchRequest, dto.SearchPage]{
		Service: func(ctx context.Context, input dto.SearchRequest) (corepipeline.Result[dto.SearchPage], error) {
			value, err := controller.service.Search(ctx, helpers.Target(input.Params.ProjectID, input.Params.TenantID), input.RequestBody)
			return corepipeline.OK(value), err
		},
	})
}
