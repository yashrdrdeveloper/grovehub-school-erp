package bootstrap

import (
	"context"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	accountclient "grovehub/services/identity/client/account"
	permissionclient "grovehub/services/identity/client/permissions"
)

type Runtime interface {
	platformbootstrap.Runtime
	session.AccessVerifier
	VerifyDelegatedSession(context.Context, string) (session.Principal, error)
	session.ProtectedRouteAuthorizer
	AccountClient() accountclient.Client
	PermissionsClient() permissionclient.Client
	PermissionsRegistrar() permissionclient.Registrar
}

type Builder interface {
	Build() (Runtime, error)
}
