package oauthcredential

import (
	"context"
	"errors"
	"grovehub/services/integration/internal/app/entity"
)

var ErrNotFound = errors.New("oauth credential not found")

// @Repository entity=OAuthCredential
type Repository interface {
	Create(ctx context.Context, credential entity.OAuthCredential) error
	GetByConnection(ctx context.Context, connectionID string) (entity.OAuthCredential, error)
	Update(ctx context.Context, credential entity.OAuthCredential) error
	DeleteByConnection(ctx context.Context, connectionID string) error
}
