package account

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/services/identity/internal/app/entity"
	apperrors "grovehub/services/identity/internal/app/errors"
)

var (
	ErrNotFound        = apperrors.ErrAccountNotFound
	ErrConflict        = apperrors.ErrAccountConflict
	ErrVersionConflict = apperrors.ErrAccountVersionConflict
)

// @Repository entity=Account
type Repository interface {
	Create(ctx context.Context, account entity.Account) error
	FindByID(ctx context.Context, accountID string) (entity.Account, error)
	FindByEmail(ctx context.Context, email string) (entity.Account, error)
	FindByUsername(ctx context.Context, username string) (entity.Account, error)
	FindByPersonGID(ctx context.Context, personGID string) (entity.Account, error)
	FindByIdempotencyKey(ctx context.Context, key string) (entity.Account, error)
	Update(ctx context.Context, account entity.Account) error
	Search(ctx context.Context, tenantID string, query coresearch.Query[string]) (coresearch.QueryResult[entity.Account], error)
}

// Reader is the read-only account projection boundary.
type Reader interface {
	FindByID(ctx context.Context, accountID string) (entity.Account, error)
	Search(ctx context.Context, tenantID string, query coresearch.Query[string]) (coresearch.QueryResult[entity.Account], error)
}
