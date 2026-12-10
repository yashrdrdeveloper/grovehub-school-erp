package replay

import (
	"context"

	"grovehub/services/audit/internal/app/entity"
)

// @Repository entity=ReplayRun
type Repository interface {
	Insert(context.Context, entity.ReplayRun) error
}
