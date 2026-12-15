package oauth

import (
	contracts "grovehub/services/integration/internal/app/adapters/mail/contracts"
	impl "grovehub/services/integration/internal/app/adapters/mail/operations/oauth/strategies/impl"
)

func NewRegistry() contracts.OAuthRegistry { return impl.NewOAuthRegistry() }
