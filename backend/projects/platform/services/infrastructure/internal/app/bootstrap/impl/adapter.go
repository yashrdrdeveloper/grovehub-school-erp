package impl

import (
	"context"
	natsadapter "grovehub/services/infrastructure/internal/app/adapters/messaging/nats"
)

func (b *composition) newAdapter(ctx context.Context) (*natsadapter.Adapter, error) {
	return natsadapter.New(ctx, b.settings)
}
