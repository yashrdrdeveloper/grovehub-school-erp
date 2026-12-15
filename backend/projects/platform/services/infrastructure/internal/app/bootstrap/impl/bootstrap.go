// Package impl composes Infrastructure's messaging runtime like Foundation's builder.
package impl

import (
	"context"
	"errors"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	errorconstants "grovehub/services/infrastructure/internal/app/constants/error"
	"log/slog"

	"gorm.io/gorm"

	bootstrap "grovehub/services/infrastructure/internal/app/bootstrap"

	config "grovehub/services/infrastructure/internal/app/config/messaging"
)

type composition struct {
	settings config.Messaging
	db       *gorm.DB
	logger   *slog.Logger
}

func Build(ctx context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
	b := &composition{settings: input.Config, db: input.DB, logger: input.Logger}
	if ctx == nil {
		return nil, context.Canceled
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if b.db == nil {
		return nil, errors.New(errorconstants.InfrastructureMessagingRequiresTheSharedPOSTGRESQLDatabaseMessage)
	}
	if err := b.settings.Validate(); err != nil {
		return nil, err
	}
	if b.logger == nil {
		b.logger = slog.Default()
	}
	repository := b.newRepository()
	store := b.newStore(repository)
	adapter, err := b.newAdapter(ctx)
	if err != nil {
		return nil, err
	}
	service, err := b.newMessaging(store, adapter)
	if err != nil {
		_ = adapter.Close()
		return nil, err
	}
	client := b.newClient(service)
	return &runtime{messagingClient: client, eventStore: store, provider: service, workers: b.newWorkers(b.newEvents(repository, adapter))}, nil
}

// NewBootstrap returns the service's typed construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
