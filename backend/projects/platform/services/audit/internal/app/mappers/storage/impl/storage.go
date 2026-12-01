package impl

import (
	dto "grovehub/services/audit/internal/app/dto/storage"
	"grovehub/services/audit/internal/app/mappers/helpers"
	"grovehub/services/audit/internal/app/mappers/storage"
	repository "grovehub/services/audit/internal/app/repository/storage"
)

type StorageMapper struct{}

var _ storage.StorageMapper = (*StorageMapper)(nil)

func NewStorageMapper() storage.StorageMapper {
	return &StorageMapper{}
}

func (mapper *StorageMapper) ToResponses(values []repository.TableStats) []dto.StorageTable {
	return helpers.MapResponses(values, mapper.ToResponse)
}
