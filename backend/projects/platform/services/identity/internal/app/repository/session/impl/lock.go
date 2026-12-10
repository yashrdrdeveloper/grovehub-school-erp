package impl

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/entity"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	queries "grovehub/services/identity/internal/app/repository/session/constants/query"
)

// LockActive validates the exact session and keeps its row locked until the
// caller's credential transaction completes. It must not run outside a transaction.
func (repository *Repository) LockActive(ctx context.Context, accountID string, sessionID string, now time.Time) (entity.Session, error) {
	if !repository.available(ctx) {
		return entity.Session{}, coredatabase.ErrMissingDatabase
	}

	if !coredatabase.TransactionActive(ctx) {
		return entity.Session{}, coredatabase.ErrMissingDatabase
	}
	var session entity.Session
	err := coredatabase.TransactionDB(ctx, repository.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(queries.LockActive, accountID, sessionID, now, now).
		Take(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Session{}, sessionrepo.ErrInvalidSession
	}
	return session, err
}
