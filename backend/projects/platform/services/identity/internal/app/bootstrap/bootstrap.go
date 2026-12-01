package bootstrap

import (
	"context"

	"grovehub/libs/core/module"
	"grovehub/libs/platform/session"
	accountclient "grovehub/services/identity/client/account"
)

type Runtime interface {
	module.Module
	session.AccessVerifier
	VerifyDelegatedSession(context.Context, string) (session.Principal, error)
	session.ProtectedRouteAuthorizer
	AccountClient() accountclient.Client
	RouteLimits() map[string]int
}

type Bootstrap interface {
	Build() (Runtime, error)
}
