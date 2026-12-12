package impl

import (
	mapper "grovehub/services/audit/internal/app/mappers/storage"
	"grovehub/services/audit/internal/app/services/storage"
	inspect "grovehub/services/audit/internal/app/services/storage/operations/inspect"
	inspectimpl "grovehub/services/audit/internal/app/services/storage/operations/inspect/impl"
)

// @Service
type Service struct{ inspect.Operation }

var _ storage.Service = (*Service)(nil)

func New(inspector storage.Inspector, mapping mapper.StorageMapper) storage.Service {
	return &Service{Operation: inspectimpl.New(inspector, mapping)}
}
