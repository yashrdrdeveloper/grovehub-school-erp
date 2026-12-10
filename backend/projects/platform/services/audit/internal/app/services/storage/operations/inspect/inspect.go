package inspect

import (
	"context"
	dto "grovehub/services/audit/internal/app/dto/storage"
	mapper "grovehub/services/audit/internal/app/mappers/storage"
	"grovehub/services/audit/internal/app/services/storage"
)

type Operation struct {
	inspector storage.Inspector
	mapper    mapper.StorageMapper
}

func New(inspector storage.Inspector, mapping mapper.StorageMapper) *Operation {
	return &Operation{inspector: inspector, mapper: mapping}
}
func (operation *Operation) Inspect(ctx context.Context, expectedDatabase string) ([]dto.StorageTable, error) {
	values, err := operation.inspector.Inspect(ctx, expectedDatabase)
	if err != nil {
		return nil, err
	}
	return operation.mapper.ToResponses(values), nil
}
