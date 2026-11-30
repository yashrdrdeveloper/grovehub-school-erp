package register

import (
	"context"

	accountdto "grovehub/services/identity/internal/app/dto/account"
)

type Operation interface {
	Execute(ctx context.Context, request accountdto.Create, key string) (accountdto.CreateResult, error)
}
