package systemmailsender

import (
	"context"
	"errors"
	"grovehub/services/integration/internal/app/entity"
)

var ErrNotFound = errors.New("system mail sender not found")

// @Repository entity=SystemMailSender
type Repository interface {
	Get(ctx context.Context, tenantID string) (entity.SystemMailSender, error)
	Set(ctx context.Context, sender entity.SystemMailSender) error
}
