package accountmembership

import (
	"context"
	"errors"

	"grovehub/services/identity/internal/app/entity"
)

var ErrNotFound = errors.New("account membership not found")

// @Repository entity=AccountMembership
type Repository interface {
	Create(ctx context.Context, membership entity.AccountMembership) error
	Find(ctx context.Context, tenantID, accountID string) (entity.AccountMembership, error)
	ListByAccountID(ctx context.Context, accountID string) ([]entity.AccountMembership, error)
}
