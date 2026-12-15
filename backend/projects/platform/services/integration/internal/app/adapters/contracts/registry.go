package contracts

import (
	providers "grovehub/services/integration/internal/app/adapters"
	dto "grovehub/services/integration/internal/app/adapters/dto"
)

type Registry interface {
	Find(id string) (providers.Provider, error)
	List() []dto.Descriptor
}
