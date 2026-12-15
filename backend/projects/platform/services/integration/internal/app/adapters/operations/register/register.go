package register

import (
	providers "grovehub/services/integration/internal/app/adapters"
	contracts "grovehub/services/integration/internal/app/adapters/contracts"
	impl "grovehub/services/integration/internal/app/adapters/operations/register/strategies/impl"
)

func NewRegistry(items ...providers.Provider) (contracts.Registry, error) {
	return impl.NewRegistry(items...)
}
