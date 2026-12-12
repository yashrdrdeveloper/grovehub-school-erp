package enqueue

import (
	"context"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
)

type EnqueueOperation interface {
	Enqueue(context.Context, dto.Event) error
}
