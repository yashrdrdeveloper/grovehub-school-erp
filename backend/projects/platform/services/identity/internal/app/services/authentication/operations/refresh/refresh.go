package refresh

import (
	"context"

	auth "grovehub/services/identity/internal/app/services/authentication"
)

type Operation interface {
	Execute(ctx context.Context, token string) (auth.RefreshResult, error)
}
