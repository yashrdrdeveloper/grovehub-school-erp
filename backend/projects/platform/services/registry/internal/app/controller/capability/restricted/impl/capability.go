package impl

import (
	"context"
	"net/http"

	"grovehub/libs/core/pipeline"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	registrycapability "grovehub/services/registry/internal/app/constants/authorization"
	"grovehub/services/registry/internal/app/controller/capability/restricted"
	"grovehub/services/registry/internal/app/controller/helpers"
	dto "grovehub/services/registry/internal/app/dto/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability"
)

type Controller struct {
	service  capabilityservice.Service
	verifier authorization.Verifier
}

var _ restricted.CapabilityController = (*Controller)(nil)

func New(service capabilityservice.Service, verifier authorization.Verifier) restricted.CapabilityController {
	return &Controller{service: service, verifier: verifier}
}

func (c *Controller) Register(w http.ResponseWriter, r *http.Request) {
	policy := helpers.Policy{
		Target: scope.Target{Level: scope.Platform}, Capability: registrycapability.CapabilityRegister,
	}
	helpers.Run(w, r, c.verifier, policy, pipeline.StructConfig[dto.RegisterRequest, dto.RegisterResponse]{
		Service: func(ctx context.Context, input dto.RegisterRequest) (pipeline.Result[dto.RegisterResponse], error) {
			count, err := c.service.Register(ctx, input.RequestBody)
			return pipeline.OK(dto.RegisterResponse{Registered: count}), err
		},
	})
}
