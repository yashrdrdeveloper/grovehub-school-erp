package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registry"
	"grovehub/services/identity/internal/app/services/registry/operations/register"
)

// @Service
type Service struct {
	registration register.Operation
}

var _ registry.Service = (*Service)(nil)

func New(registration register.Operation) registry.Service {
	return &Service{registration: registration}
}

func (service *Service) Register(ctx context.Context, request registry.Request) (registry.Result, error) {
	if utils.IsNull(ctx) || utils.IsNull(service) || utils.IsNull(service.registration) {
		return registry.Result{}, authorization.ErrUnavailable
	}
	return service.registration.Execute(ctx, request)
}
