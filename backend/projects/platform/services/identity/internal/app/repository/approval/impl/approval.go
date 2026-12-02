package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	producer "grovehub/services/identity/internal/app/events/producers/approval"
	"grovehub/services/identity/internal/app/repository/approval"
)

type Repository struct {
	db       *gorm.DB
	recorder producer.Recorder
}

var _ approval.Repository = (*Repository)(nil)

func New(db *gorm.DB, recorder producer.Recorder) approval.Repository {
	return &Repository{db: db, recorder: recorder}
}

func (repository *Repository) dbFor(ctx context.Context) *gorm.DB {
	return coredatabase.TransactionDB(ctx, repository.db)
}
