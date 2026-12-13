package changed

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
)

type Operation interface {
	Enqueue(context.Context, string, *entity.Account, *entity.Account) error
}
