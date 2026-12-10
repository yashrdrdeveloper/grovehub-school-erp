package impl

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/storage"
	mapper "grovehub/services/audit/internal/app/mappers/storage"
	mapperimpl "grovehub/services/audit/internal/app/mappers/storage/impl"
	"grovehub/services/audit/internal/app/services/storage"
)

// @Service
type Service struct {
	inspector storage.Inspector
	mapper    mapper.StorageMapper
}

var _ storage.Service = (*Service)(nil)

func New(inspector storage.Inspector) storage.Service {
	return &Service{inspector: inspector, mapper: mapperimpl.NewStorageMapper()}
}

func (service *Service) Inspect(ctx context.Context, expectedDatabase string) ([]dto.StorageTable, error) {
	values, err := service.inspector.Inspect(ctx, expectedDatabase)
	if err != nil {
		return nil, err
	}
	return service.mapper.ToResponses(values), nil
}
