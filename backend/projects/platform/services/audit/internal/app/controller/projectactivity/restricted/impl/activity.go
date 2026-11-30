package impl

import (
	"context"
	"net/http"

	"grovehub/libs/core/pipeline"
	capability "grovehub/services/audit/internal/app/constants/capability"
	"grovehub/services/audit/internal/app/controller/projectactivity/restricted"
	"grovehub/services/audit/internal/app/controller/projectactivity/restricted/helpers"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity"
	"grovehub/services/registry/client/authorization"
)

type controller struct {
	service  projectactivity.Service
	verifier authorization.Verifier
}

func New(service projectactivity.Service, verifier authorization.Verifier) restricted.ProjectActivityController {
	return &controller{service: service, verifier: verifier}
}

func (c *controller) Write(w http.ResponseWriter, r *http.Request) {
	helpers.Run(w, r, c.verifier, capability.ProjectActivityWrite, pipeline.StructConfig[dto.WriteRequest, pipeline.Empty]{
		Service: func(ctx context.Context, input dto.WriteRequest) (pipeline.Result[pipeline.Empty], error) {
			return pipeline.NoContent(), c.service.Write(ctx, input.Params.ProjectID, input.RequestBody)
		},
	})
}

func (c *controller) Search(w http.ResponseWriter, r *http.Request) {
	helpers.Run(w, r, c.verifier, capability.ProjectActivityRead, pipeline.StructConfig[dto.SearchRequest, dto.SearchPage]{
		Service: func(ctx context.Context, input dto.SearchRequest) (pipeline.Result[dto.SearchPage], error) {
			page, err := c.service.Search(ctx, input.Params.ProjectID, input.RequestBody)
			return pipeline.OK(page), err
		},
	})
}
