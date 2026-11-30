package receipt

import (
	"context"
	"errors"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
)

var ErrConflict = errors.New("mutation receipt conflict")

// @Repository entity=MutationReceipt
type Repository interface {
	Insert(context.Context, entity.MutationReceipt) error
	Get(context.Context, scope.Target, string) (entity.MutationReceipt, error)
	Search(context.Context, scope.Target, dto.SearchInput) ([]entity.MutationReceipt, error)
}

// Storage adds startup checks without expanding the business repository contract.
type Storage interface {
	Repository
	Check() error
}
