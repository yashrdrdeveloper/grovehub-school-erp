package impl

import (
	"context"
	bootstraplib "grovehub/libs/platform/bootstrap"
	client "grovehub/services/infrastructure/client/messaging"
	"grovehub/services/infrastructure/internal/app/bootstrap"

	messagingservice "grovehub/services/infrastructure/internal/app/services/messaging"
)

func (*runtime) Routes() bootstraplib.Routes { return nil }
func (module *runtime) Start(startup, workers context.Context) error {
	if err := startup.Err(); err != nil {
		return err
	}
	return module.lifecycle.Start(workers, module.workers...)
}
func (module *runtime) Ready(ctx context.Context) error {
	if ctx == nil {
		return bootstraplib.ErrContextRequired
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := module.lifecycle.Ready(ctx, len(module.workers) > 0); err != nil {
		return err
	}
	return module.provider.Health(ctx)
}
func (module *runtime) Close(ctx context.Context) error {
	return module.lifecycle.Close(ctx, module.provider.Close)
}

type runtime struct {
	messagingClient client.MessagingClient
	eventStore      client.EventStore
	provider        messagingservice.Service
	lifecycle       bootstraplib.Workers
	workers         []func(context.Context)
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) MessagingClient() client.MessagingClient { return module.messagingClient }
func (module *runtime) EventStore() client.EventStore           { return module.eventStore }
