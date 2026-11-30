package impl

import (
	"context"

	"gorm.io/gorm"

	dto "grovehub/services/audit/internal/app/dto/storage"
	mapper "grovehub/services/audit/internal/app/mappers/storage"
	mapperimpl "grovehub/services/audit/internal/app/mappers/storage/impl"
	repository "grovehub/services/audit/internal/app/repository/storage"
	repositoryimpl "grovehub/services/audit/internal/app/repository/storage/impl"
	"grovehub/services/audit/internal/app/services/storage"
)

// @Service
type Service struct {
	repository repository.Repository
	mapper     mapper.StorageMapper
}

var _ storage.Service = (*Service)(nil)

func New(repository repository.Repository) storage.Service {
	return &Service{repository: repository, mapper: mapperimpl.NewStorageMapper()}
}

func (service *Service) Inspect(ctx context.Context, expectedDatabase string) ([]dto.StorageTable, error) {
	values, err := service.repository.Inspect(ctx, expectedDatabase)
	if err != nil {
		return nil, err
	}
	return service.mapper.ToResponses(values), nil
}

// InspectStorage composes the operator-only read-only storage operation.
func InspectStorage(ctx context.Context, db *gorm.DB, expectedDatabase string) ([]dto.StorageTable, error) {
	return New(repositoryimpl.New(db)).Inspect(ctx, expectedDatabase)
}
