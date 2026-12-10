package impl

import (
	"context"
	"errors"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	constants "grovehub/services/identity/internal/app/repository/passwordcredential/constants"
	queries "grovehub/services/identity/internal/app/repository/passwordcredential/constants/query"
)

type Repository struct {
	db *gorm.DB
}

var _ credentialrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB) credentialrepo.Repository {
	return &Repository{db: db}
}

func (repository *Repository) Find(ctx context.Context, accountID string) (entity.PasswordCredential, error) {
	if !repository.available(ctx) {
		return entity.PasswordCredential{}, coredatabase.ErrMissingDatabase
	}

	var credential entity.PasswordCredential
	err := coredatabase.TransactionDB(ctx, repository.db).
		Where(queries.Find, accountID).
		Take(&credential).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.PasswordCredential{}, credentialrepo.ErrNotFound
	}
	return credential, err
}

func (repository *Repository) Create(ctx context.Context, credential entity.PasswordCredential) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	return coredatabase.TransactionDB(ctx, repository.db).Create(&credential).Error
}

func (repository *Repository) Update(ctx context.Context, credential entity.PasswordCredential) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	result := coredatabase.TransactionDB(ctx, repository.db).
		Model(&entity.PasswordCredential{}).
		Where(queries.Update, credential.AccountID, credential.Version-constants.VersionPredecessorOffset).
		Updates(map[string]any{
			queries.ColumnPasswordHash:      credential.PasswordHash,
			queries.ColumnPasswordChangedAt: credential.PasswordChangedAt,
			queries.ColumnVersion:           credential.Version,
			queries.ColumnUpdatedAt:         credential.UpdatedAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if utils.IsNotEqual(result.RowsAffected, 1) {
		return credentialrepo.ErrVersionConflict
	}
	return nil
}

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}
