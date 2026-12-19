package authentication

import (
	"context"
	identityauth "grovehub/services/identity/client/authentication/dto"
)

type Service interface {
	Login(context.Context, identityauth.Login) (identityauth.LoginGrant, error)
}
