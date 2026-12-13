package changed

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
)

type Operation interface {
	Record(context.Context, entity.Account, entity.Account) error
}
