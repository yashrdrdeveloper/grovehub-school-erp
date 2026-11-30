package storage

import (
	dto "grovehub/services/audit/internal/app/dto/storage"
	repository "grovehub/services/audit/internal/app/repository/storage"
)

// @Mapper StorageMapper
type StorageMapper interface {
	// @Mapping Name=value.Name
	// @Mapping TableBytes=value.TableBytes
	// @Mapping IndexBytes=value.IndexBytes
	// @Mapping TotalBytes=value.TotalBytes
	// @Mapping EstimatedRows=value.EstimatedRows
	// @Mapping DeadRows=value.DeadRows
	ToResponse(value repository.TableStats) dto.StorageTable
	ToResponses(values []repository.TableStats) []dto.StorageTable
}
