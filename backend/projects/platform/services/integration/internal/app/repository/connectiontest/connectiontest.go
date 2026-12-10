package connectiontest

import (
	"context"
	"grovehub/services/integration/internal/app/entity"
)

// @Repository entity=ConnectionTest
type Repository interface {
	Create(ctx context.Context, test entity.ConnectionTest) error
	ListByConnection(ctx context.Context, connectionID string, limit int) ([]entity.ConnectionTest, error)
}
