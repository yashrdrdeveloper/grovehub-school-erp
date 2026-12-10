package oauthcredential

import (
	"context"
	"grovehub/services/integration/internal/app/entity"
)

// @Repository entity=OAuthCredential
type Repository interface {
	Create(ctx context.Context, credential entity.OAuthCredential) error
	GetByConnection(ctx context.Context, connectionID string) (entity.OAuthCredential, error)
	Update(ctx context.Context, credential entity.OAuthCredential) error
	DeleteByConnection(ctx context.Context, connectionID string) error
}
