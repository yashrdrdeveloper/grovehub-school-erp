package impl

import (
	"context"
	"net/http"

	"grovehub/libs/core/pipeline"
	"grovehub/libs/platform/authorization"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	"grovehub/services/registry/internal/app/controller/helpers"
	"grovehub/services/registry/internal/app/controller/tenant/restricted"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	tenantmapper "grovehub/services/registry/internal/app/mappers/tenant"
	"grovehub/services/registry/internal/app/services/tenant"
)

type Controller struct {
	service  tenant.TenantService
	verifier authorization.Verifier
	mapper   tenantmapper.Mapper
}

func New(service tenant.TenantService, verifier authorization.Verifier, mapper tenantmapper.Mapper) restricted.TenantController {
	return &Controller{service: service, verifier: verifier, mapper: mapper}
}

func (c *Controller) Get(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: helpers.TenantTarget(r), Capability: capability.TenantRead, AllowInactiveTarget: true}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.GetRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.GetRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.Get(ctx, input.Params.ProjectID, input.Params.TenantID)
			return pipeline.OK(c.mapper.ToResponse(value)), err
		},
	})
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: helpers.ProjectTarget(r), Capability: capability.TenantCreate}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.CreateRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.CreateRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.Create(ctx, input.Params.ProjectID, input.RequestBody)
			return pipeline.Created(c.mapper.ToResponse(value)), err
		},
	})
}

func (c *Controller) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: helpers.TenantTarget(r), Capability: capability.TenantStatus, AllowInactiveTarget: true}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.StatusRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.StatusRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.ChangeStatus(ctx, input.Params.ProjectID, input.Params.TenantID, input.RequestBody)
			return pipeline.OK(c.mapper.ToResponse(value)), err
		},
	})
}
