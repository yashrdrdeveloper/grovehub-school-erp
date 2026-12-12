package impl

import (
	"context"
	"net/http"

	"grovehub/libs/core/pipeline"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	"grovehub/services/registry/internal/app/controller/helpers"
	"grovehub/services/registry/internal/app/controller/project/restricted"
	dto "grovehub/services/registry/internal/app/dto/project"
	projectmapper "grovehub/services/registry/internal/app/mappers/project"
	"grovehub/services/registry/internal/app/services/project"
)

func (c *Controller) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: helpers.ProjectTarget(r), Capability: capability.ProjectStatus, AllowInactiveTarget: true}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.StatusRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.StatusRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.ChangeStatus(ctx, input.Params.ProjectID, input.RequestBody)
			if err != nil {
				return pipeline.Result[dto.Response]{}, err
			}
			return pipeline.OK(c.mapper.ToResponse(value)), nil
		},
	})
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: scope.Target{Level: scope.Platform}, Capability: capability.ProjectCreate}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.CreateRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.CreateRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.Create(ctx, input.RequestBody)
			if err != nil {
				return pipeline.Result[dto.Response]{}, err
			}
			return pipeline.Created(c.mapper.ToResponse(value)), nil
		},
	})
}

type Controller struct {
	service  project.ProjectService
	verifier authorization.Verifier
	mapper   projectmapper.Mapper
}

var _ restricted.ProjectController = (*Controller)(nil)

func New(service project.ProjectService, verifier authorization.Verifier, mapper projectmapper.Mapper) restricted.ProjectController {
	return &Controller{service: service, verifier: verifier, mapper: mapper}
}

func (c *Controller) Get(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: helpers.ProjectTarget(r), Capability: capability.ProjectRead}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.GetRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.GetRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.Get(ctx, input.Params.ProjectID)
			if err != nil {
				return pipeline.Result[dto.Response]{}, err
			}
			return pipeline.OK(c.mapper.ToResponse(value)), nil
		},
	})
}
