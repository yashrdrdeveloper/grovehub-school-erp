package impl

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/integration/internal/app/entity"
	"grovehub/services/integration/internal/app/repository/oauthcredential"
	"grovehub/services/integration/internal/app/repository/oauthcredential/constants/query"
)

var ErrNotFound = errors.New("oauth credential not found")

type Repository struct{ db *gorm.DB }

var _ oauthcredential.Repository = (*Repository)(nil)

func New(db *gorm.DB) oauthcredential.Repository { return &Repository{db: db} }
func (repository *Repository) Create(ctx context.Context, credential entity.OAuthCredential) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Create(&credential).Error
}
func (repository *Repository) GetByConnection(ctx context.Context, connectionID string) (entity.OAuthCredential, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return entity.OAuthCredential{}, database.ErrMissingDatabase
	}
	var credential entity.OAuthCredential
	err := database.TransactionDB(ctx, repository.db).Where(query.Connection, connectionID).Take(&credential).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.OAuthCredential{}, ErrNotFound
	}
	return credential, err
}
func (repository *Repository) Update(ctx context.Context, credential entity.OAuthCredential) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	result := database.TransactionDB(ctx, repository.db).Model(&entity.OAuthCredential{}).Where(query.Connection, credential.ConnectionID).Updates(map[string]any{"ciphertext": credential.Ciphertext, "updated_at": credential.UpdatedAt})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrNotFound
	}
	return nil
}
func (repository *Repository) DeleteByConnection(ctx context.Context, connectionID string) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Where(query.Connection, connectionID).Delete(&entity.OAuthCredential{}).Error
}
