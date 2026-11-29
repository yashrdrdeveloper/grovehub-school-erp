package receipt

import (
	"context"
	"errors"

	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/entity"
)

var ErrConflict = errors.New("mutation receipt conflict")

type Repository interface {
	Insert(context.Context, entity.MutationReceipt) error
	Get(context.Context, scope.Target, string) (entity.MutationReceipt, error)
}
