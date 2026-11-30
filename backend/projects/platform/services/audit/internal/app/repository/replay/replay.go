package replay

import (
	"context"

	"grovehub/services/audit/internal/app/entity"
)

type Repository interface {
	Insert(context.Context, entity.ReplayRun) error
}
