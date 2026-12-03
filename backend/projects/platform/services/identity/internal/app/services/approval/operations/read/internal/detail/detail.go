package detail

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/approval"
)

type Operation interface {
	Execute(ctx context.Context, requestID string) (dto.Detail, error)
}
