package impl

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/entity"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	constants "grovehub/services/identity/internal/app/repository/session/constants"
	queries "grovehub/services/identity/internal/app/repository/session/constants/query"
)

func (repository *Repository) FindAccess(ctx context.Context, digest string, now time.Time) (entity.Session, error) {
	if !repository.available(ctx) {
		return entity.Session{}, coredatabase.ErrMissingDatabase
	}

	var session entity.Session
	err := coredatabase.TransactionDB(ctx, repository.db).
		Where(queries.FindAccess, digest, now).
		Take(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Session{}, sessionrepo.ErrInvalidSession
	}
	return session, err
}

func (repository *Repository) FindRefresh(ctx context.Context, digest string, now time.Time) (entity.Session, error) {
	if !repository.available(ctx) {
		return entity.Session{}, coredatabase.ErrMissingDatabase
	}

	var session entity.Session
	err := coredatabase.TransactionDB(ctx, repository.db).
		Where(queries.FindRefresh, digest, now).
		Take(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Session{}, sessionrepo.ErrInvalidSession
	}
	return session, err
}

func (repository *Repository) List(ctx context.Context, accountID string) ([]entity.Session, error) {
	if !repository.available(ctx) {
		return nil, coredatabase.ErrMissingDatabase
	}

	var sessions []entity.Session
	query := coredatabase.TransactionDB(ctx, repository.db).
		Where(queries.ListActive, accountID, time.Now().UTC())
	if actor, ok := platformsession.PrincipalFrom(ctx); ok {
		if utils.IsNotEqual(actor.AccountID, accountID) {
			return nil, sessionrepo.ErrInvalidSession
		}
		if utils.IsNotEmpty(actor.TenantID) || actor.SessionGeneration > 0 {
			query = query.Where(queries.SessionGeneration, actor.TenantID, actor.SessionGeneration)
		}
	}
	err := query.Order(queries.ListOrder).
		Limit(constants.TenantSessionBatchLimit).
		Find(&sessions).Error
	return sessions, err
}

// FindDelegated validates the referenced session without exposing session secrets.
func (repository *Repository) FindDelegated(ctx context.Context, sessionID string, now time.Time) (entity.Session, error) {
	if !repository.available(ctx) {
		return entity.Session{}, coredatabase.ErrMissingDatabase
	}

	var session entity.Session
	err := coredatabase.TransactionDB(ctx, repository.db).
		Where(queries.FindDelegated, sessionID, now, now).
		Take(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Session{}, sessionrepo.ErrInvalidSession
	}
	return session, err
}
