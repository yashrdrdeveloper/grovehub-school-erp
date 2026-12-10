package systemmailsender

import (
	"context"
	"grovehub/services/integration/internal/app/entity"
)

// @Repository entity=SystemMailSender
type Repository interface {
	Get(ctx context.Context, tenantID string) (entity.SystemMailSender, error)
	Set(ctx context.Context, sender entity.SystemMailSender) error
}
