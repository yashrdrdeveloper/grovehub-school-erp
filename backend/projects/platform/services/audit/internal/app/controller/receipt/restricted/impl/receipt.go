package impl

import (
	"context"
	"net/http"

	"grovehub/libs/core/pipeline"
	capability "grovehub/services/audit/internal/app/constants/receipt"
	"grovehub/services/audit/internal/app/controller/receipt/restricted"
	"grovehub/services/audit/internal/app/controller/receipt/restricted/helpers"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/services/receipt"
	"grovehub/services/registry/client/authorization"
)

type controller struct {
	service receipt.Service
	verifier authorization.Verifier
}

func New(service receipt.Service, verifier authorization.Verifier) restricted.ReceiptController {
	return &controller{service: service, verifier: verifier}
}

func (c *controller) Write(w http.ResponseWriter, r *http.Request) {
	helpers.Run(w, r, c.verifier, capability.WriteCapability, pipeline.StructConfig[dto.WriteRequest, pipeline.Empty]{
		Service: func(ctx context.Context, input dto.WriteRequest) (pipeline.Result[pipeline.Empty], error) {
			return pipeline.NoContent(), c.service.Write(ctx, helpers.Target(input.Params.ProjectID, input.Params.TenantID), input.RequestBody)
		},
	})
}

func (c *controller) Get(w http.ResponseWriter, r *http.Request) {
	helpers.Run(w, r, c.verifier, capability.ReadCapability, pipeline.StructConfig[dto.GetRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.GetRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.Get(ctx, helpers.Target(input.Params.ProjectID, input.Params.TenantID), input.Params.ExecutionID)
			return pipeline.OK(value), err
		},
	})
}

func (c *controller) Search(w http.ResponseWriter, r *http.Request) {
	helpers.Run(w, r, c.verifier, capability.ReadCapability, pipeline.StructConfig[dto.SearchRequest, dto.SearchPage]{
		Service: func(ctx context.Context, input dto.SearchRequest) (pipeline.Result[dto.SearchPage], error) {
			value, err := c.service.Search(ctx, helpers.Target(input.Params.ProjectID, input.Params.TenantID), input.RequestBody)
			return pipeline.OK(value), err
		},
	})
}
