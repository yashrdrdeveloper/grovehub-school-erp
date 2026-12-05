package bootstrap

import (
	"context"

	"grovehub/libs/core/module"
	"grovehub/libs/platform/session"
	accountclient "grovehub/services/identity/client/account"
	permissionclient "grovehub/services/identity/client/permissions"
)

type Runtime interface {
	module.Module
	session.AccessVerifier
	VerifyDelegatedSession(context.Context, string) (session.Principal, error)
	session.ProtectedRouteAuthorizer
	AccountClient() accountclient.Client
	PermissionsClient() permissionclient.Client
	RouteLimits() map[string]int
}

type Bootstrap interface {
	Build() (Runtime, error)
}
