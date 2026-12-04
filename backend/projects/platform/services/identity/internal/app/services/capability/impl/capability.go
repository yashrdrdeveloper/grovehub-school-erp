package impl

import (
	"context"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/capability"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/capability"
	"grovehub/services/identity/internal/app/services/capability/operations/catalog"
	"grovehub/services/identity/internal/app/services/capability/operations/discover"
)

// @Service
type Service struct {
	discovery discover.Operation
	catalog   catalog.Operation
}

var _ capability.Service = (*Service)(nil)

func New(discovery discover.Operation, catalogOperation catalog.Operation) capability.Service {
	return &Service{discovery: discovery, catalog: catalogOperation}
}

func (service *Service) Discover(ctx context.Context) (dto.Discovery, error) {
	if utils.IsNull(service) || utils.IsNull(service.discovery) {
		return dto.Discovery{}, authorization.ErrUnavailable
	}
	return service.discovery.Execute(ctx)
}

func (service *Service) Catalog(ctx context.Context) (dto.Catalog, error) {
	if utils.IsNull(service) || utils.IsNull(service.catalog) {
		return dto.Catalog{}, authorization.ErrUnavailable
	}
	return service.catalog.Execute(ctx)
}
