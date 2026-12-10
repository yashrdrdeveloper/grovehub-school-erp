package impl

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/integration/internal/app/entity"
	"grovehub/services/integration/internal/app/repository/oauthstate"
	"grovehub/services/integration/internal/app/repository/oauthstate/constants/query"
	"time"
)

var ErrNotFound = errors.New("oauth state not found")

type Repository struct{ db *gorm.DB }

var _ oauthstate.Repository = (*Repository)(nil)

func New(db *gorm.DB) oauthstate.Repository { return &Repository{db: db} }
func (repository *Repository) Create(ctx context.Context, state entity.OAuthState) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Create(&state).Error
}
func (repository *Repository) Consume(ctx context.Context, hash string, now time.Time, projectID *string) (entity.OAuthState, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return entity.OAuthState{}, database.ErrMissingDatabase
	}
	var state entity.OAuthState
	db := database.TransactionDB(ctx, repository.db).Clauses(clause.Returning{}).Where(query.Valid, hash, now)
	if projectID != nil {
		db = db.Where(query.Project, *projectID)
	}
	err := db.Delete(&state).Error
	if err != nil {
		return entity.OAuthState{}, err
	}
	if state.Hash == "" {
		return entity.OAuthState{}, ErrNotFound
	}
	return state, nil
}

func (repository *Repository) DeleteByConnection(ctx context.Context, connectionID string) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Where(query.Connection, connectionID).Delete(&entity.OAuthState{}).Error
}
