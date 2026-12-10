package storage

import (
	dto "grovehub/services/audit/internal/app/dto/storage"
	"grovehub/services/audit/internal/app/services/storage"
)

// @Mapper StorageMapper
type StorageMapper interface {
	// @Mapping Name=value.Name
	// @Mapping TableBytes=value.TableBytes
	// @Mapping IndexBytes=value.IndexBytes
	// @Mapping TotalBytes=value.TotalBytes
	// @Mapping EstimatedRows=value.EstimatedRows
	// @Mapping DeadRows=value.DeadRows
	ToResponse(value storage.TableStats) dto.StorageTable
	ToResponses(values []storage.TableStats) []dto.StorageTable
}
