package eventstore

import (
	"context"

	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
)

type Store interface {
	Enqueue(context.Context, dto.Event) error
}
