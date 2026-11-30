package impl

import (
	dto "grovehub/services/audit/internal/app/dto/storage"
	"grovehub/services/audit/internal/app/mappers/storage"
	repository "grovehub/services/audit/internal/app/repository/storage"
)

type StorageMapper struct{}

var _ storage.StorageMapper = (*StorageMapper)(nil)

func NewStorageMapper() storage.StorageMapper {
	return &StorageMapper{}
}

func (mapper *StorageMapper) ToResponses(values []repository.TableStats) []dto.StorageTable {
	if values == nil {
		return nil
	}
	result := make([]dto.StorageTable, 0, len(values))
	for _, value := range values {
		result = append(result, mapper.ToResponse(value))
	}
	return result
}
