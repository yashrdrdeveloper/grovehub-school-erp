package impl

import (
	"context"
	"grovehub/services/infrastructure/internal/app/bootstrap/constants"
	dispatch "grovehub/services/infrastructure/internal/app/services/messaging/operations/dispatch"
)

func (b *composition) newWorkers(dispatcher dispatch.Operation) []func(context.Context) {
	return []func(context.Context){func(ctx context.Context) { dispatcher.Run(ctx, constants.DispatchInterval) }}
}
