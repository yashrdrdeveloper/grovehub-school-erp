package impl

import (
	dto "grovehub/services/audit/internal/app/dto/storage"
	"grovehub/services/audit/internal/app/mappers/helpers"
	"grovehub/services/audit/internal/app/mappers/storage"
	storageservice "grovehub/services/audit/internal/app/services/storage"
)

type StorageMapper struct{}

var _ storage.StorageMapper = (*StorageMapper)(nil)

func NewStorageMapper() storage.StorageMapper {
	return &StorageMapper{}
}

func (mapper *StorageMapper) ToResponses(values []storageservice.TableStats) []dto.StorageTable {
	return helpers.MapResponses(values, mapper.ToResponse)
}
