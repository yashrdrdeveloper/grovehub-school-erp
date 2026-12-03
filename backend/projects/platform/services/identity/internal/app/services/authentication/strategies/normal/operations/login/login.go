package login

import (
	"context"

	authdto "grovehub/services/identity/internal/app/dto/authentication"
	auth "grovehub/services/identity/internal/app/services/authentication"
)

type Operation interface {
	Execute(ctx context.Context, input authdto.Login, userAgent string) (auth.SessionResult, error)
}
