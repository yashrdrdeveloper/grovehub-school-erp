package oauthstate

import (
	"context"
	"grovehub/services/integration/internal/app/entity"
	"time"
)

// @Repository entity=OAuthState
type Repository interface {
	Create(ctx context.Context, state entity.OAuthState) error
	Consume(ctx context.Context, hash string, now time.Time, projectID *string) (entity.OAuthState, error)
	DeleteByConnection(ctx context.Context, connectionID string) error
}
