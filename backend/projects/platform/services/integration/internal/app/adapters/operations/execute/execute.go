package execute

import (
	contracts "grovehub/services/integration/internal/app/adapters/contracts"
	impl "grovehub/services/integration/internal/app/adapters/operations/execute/strategies/impl"
)

func NewActionRegistry() contracts.ActionRegistry { return impl.NewActionRegistry() }
