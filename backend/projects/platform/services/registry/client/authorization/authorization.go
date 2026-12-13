// Package authorization exposes Registry-specific live authorization and remote client configuration.
package authorization

import (
	internal "grovehub/services/registry/internal/app/client/authorization"
	implementation "grovehub/services/registry/internal/app/client/authorization/impl"
)

type (
	Client       = internal.Client
	TenantState  = internal.TenantState
	RemoteConfig = internal.RemoteConfig
)

var NewRemoteHandler = implementation.NewRemoteHandler
