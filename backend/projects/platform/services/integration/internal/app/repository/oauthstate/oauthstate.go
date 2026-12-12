package oauthstate

import (
	"context"
	"errors"
	"grovehub/services/integration/internal/app/entity"
	"time"
)

var ErrNotFound = errors.New("oauth state not found")

// @Repository entity=OAuthState
type Repository interface {
	Create(ctx context.Context, state entity.OAuthState) error
	Consume(ctx context.Context, hash string, now time.Time, projectID *string) (entity.OAuthState, error)
	DeleteByConnection(ctx context.Context, connectionID string) error
}
