package impl

import (
	"context"

	"grovehub/libs/core/utils"
	registryrepo "grovehub/services/identity/internal/app/repository/registry"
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

func (service *Service) Register(ctx context.Context, request registry.Request) (registryrepo.Result, error) {
	if utils.IsNull(ctx) || utils.IsNull(service) || utils.IsNull(service.registration) {
		return registryrepo.Result{}, authorization.ErrUnavailable
	}
	return service.registration.Execute(ctx, request)
}
