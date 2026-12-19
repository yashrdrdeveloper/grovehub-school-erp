package impl

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	queries "grovehub/services/identity/internal/app/repository/account/constants/query"
)

func (repository *Repository) find(ctx context.Context, field string, value any) (entity.Account, error) {
	if !repository.available(ctx) {
		return entity.Account{}, coredatabase.ErrMissingDatabase
	}

	var account entity.Account
	err := repository.projection(ctx).Where(field+queries.EqualityPredicate, value).Take(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Account{}, accountrepo.ErrNotFound
	}
	if err != nil {
		return entity.Account{}, err
	}
	if err := checkOwner(ctx, account.TenantID); err != nil {
		return entity.Account{}, err
	}
	return account, nil
}

func (repository *Repository) FindByID(ctx context.Context, accountID string) (entity.Account, error) {
	id, err := uuid.Parse(accountID)
	if err != nil || id == uuid.Nil {
		return entity.Account{}, accountrepo.ErrNotFound
	}
	return repository.find(ctx, queries.FindID, id.String())
}

func (repository *Repository) FindByEmail(ctx context.Context, email string) (entity.Account, error) {
	return repository.find(ctx, queries.FindEmail, strings.ToLower(email))
}

func (repository *Repository) FindByUsername(ctx context.Context, username string) (entity.Account, error) {
	return repository.find(ctx, queries.FindUsername, strings.ToLower(username))
}

func (repository *Repository) FindByPersonGID(ctx context.Context, gid string) (entity.Account, error) {
	if !repository.available(ctx) {
		return entity.Account{}, coredatabase.ErrMissingDatabase
	}
	var account entity.Account
	err := repository.dbFor(ctx).Table(queries.AccountTable).Select(queries.AccountProjection).
		Where(queries.FindPerson+queries.EqualityPredicate, gid).Take(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Account{}, accountrepo.ErrNotFound
	}
	return account, err
}

func (repository *Repository) FindByIdempotencyKey(ctx context.Context, key string) (entity.Account, error) {
	return repository.find(ctx, queries.FindIdempotencyKey, key)
}
