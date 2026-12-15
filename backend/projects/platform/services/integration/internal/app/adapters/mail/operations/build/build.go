package build

import (
	mailprovider "grovehub/services/integration/internal/app/adapters/mail"
	impl "grovehub/services/integration/internal/app/adapters/mail/operations/build/strategies/impl"
)

func NewFactory() mailprovider.Factory { return impl.NewFactory() }
