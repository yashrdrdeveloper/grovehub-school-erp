package session

import (
	"context"
	"errors"

	"grovehub/services/identity/internal/app/entity"
	"time"
)

var ErrInvalidSession = errors.New("invalid or expired session")

// @Repository entity=Session
type Repository interface {
	Create(ctx context.Context, session entity.Session) error
	FindAccess(ctx context.Context, digest string, now time.Time) (entity.Session, error)
	LockActive(ctx context.Context, accountID string, sessionID string, now time.Time) (entity.Session, error)
	FindRefresh(ctx context.Context, digest string, now time.Time) (entity.Session, error)
	Rotate(ctx context.Context, session entity.Session, previousRefreshDigest string) error
	Reauthenticate(ctx context.Context, sessionID string, when time.Time) error
	List(ctx context.Context, accountID string) ([]entity.Session, error)
	Revoke(ctx context.Context, accountID string, sessionID string) error
	RevokeAll(ctx context.Context, accountID string) (int64, error)
}

// AccessReader supplies the two session lookups needed by the access verifier.
type AccessReader interface {
	FindAccess(ctx context.Context, digest string, now time.Time) (entity.Session, error)
	FindDelegated(ctx context.Context, sessionID string, now time.Time) (entity.Session, error)
}

// ReconciliationStore operates on stale tenant session generations.
type ReconciliationStore interface {
	ListTenants(ctx context.Context, after string, limit int) ([]string, error)
	RevokeBefore(ctx context.Context, tenant string, generation int64) (int64, error)
}
