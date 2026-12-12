package impl

import (
	"context"
	"net/http"

	"grovehub/libs/core/pipeline"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	"grovehub/services/registry/internal/app/controller/helpers"
	"grovehub/services/registry/internal/app/controller/workload/restricted"
	dto "grovehub/services/registry/internal/app/dto/workload"
	workloadmapper "grovehub/services/registry/internal/app/mappers/workload"
	"grovehub/services/registry/internal/app/services/workload"
)

func (c *Controller) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: scope.Target{Level: scope.Platform}, Capability: capability.WorkloadStatus}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.StatusRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.StatusRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.ChangeStatus(ctx, input.Params.WorkloadID, input.RequestBody)
			if err != nil {
				return pipeline.Result[dto.Response]{}, err
			}
			return pipeline.OK(c.mapper.ToResponse(value)), nil
		},
	})
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: scope.Target{Level: scope.Platform}, Capability: capability.WorkloadCreate}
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

func (c *Controller) CreateGrant(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: scope.Target{Level: scope.Platform}, Capability: capability.GrantCreate}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.GrantRequest, dto.GrantResponse]{
		Service: func(ctx context.Context, input dto.GrantRequest) (pipeline.Result[dto.GrantResponse], error) {
			value, err := c.service.CreateGrant(ctx, input.Params.WorkloadID, input.RequestBody)
			return pipeline.Created(dto.GrantResponse{GrantID: value}), err
		},
	})
}

type Controller struct {
	service  workload.WorkloadService
	verifier authorization.Verifier
	mapper   workloadmapper.Mapper
}

var _ restricted.WorkloadController = (*Controller)(nil)

func New(service workload.WorkloadService, verifier authorization.Verifier, mapper workloadmapper.Mapper) restricted.WorkloadController {
	return &Controller{service: service, verifier: verifier, mapper: mapper}
}

func (c *Controller) Get(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: scope.Target{Level: scope.Platform}, Capability: capability.WorkloadRead}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.GetRequest, dto.Response]{
		Service: func(ctx context.Context, input dto.GetRequest) (pipeline.Result[dto.Response], error) {
			value, err := c.service.Get(ctx, input.Params.WorkloadID)
			if err != nil {
				return pipeline.Result[dto.Response]{}, err
			}
			return pipeline.OK(c.mapper.ToResponse(value)), nil
		},
	})
}

func (c *Controller) RegisterKey(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: scope.Target{Level: scope.Platform}, Capability: capability.KeyRegister}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.KeyRequest, pipeline.Empty]{
		Service: func(ctx context.Context, input dto.KeyRequest) (pipeline.Result[pipeline.Empty], error) {
			return pipeline.NoContent(), c.service.RegisterKey(ctx, input.Params.WorkloadID, input.RequestBody)
		},
	})
}

func (c *Controller) RevokeGrant(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: scope.Target{Level: scope.Platform}, Capability: capability.GrantRevoke}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.RevokeGrantRequest, pipeline.Empty]{
		Service: func(ctx context.Context, input dto.RevokeGrantRequest) (pipeline.Result[pipeline.Empty], error) {
			return pipeline.NoContent(), c.service.RevokeGrant(ctx, input.Params.WorkloadID, input.Params.GrantID)
		},
	})
}

func (c *Controller) RevokeKey(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{Target: scope.Target{Level: scope.Platform}, Capability: capability.KeyRevoke}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.RevokeKeyRequest, pipeline.Empty]{
		Service: func(ctx context.Context, input dto.RevokeKeyRequest) (pipeline.Result[pipeline.Empty], error) {
			return pipeline.NoContent(), c.service.RevokeKey(ctx, input.Params.WorkloadID, input.Params.KeyID)
		},
	})
}
