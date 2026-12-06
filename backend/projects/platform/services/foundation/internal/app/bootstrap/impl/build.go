// Package impl composes Foundation's module dependencies behind Bootstrap.
package impl

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	infrastructureimpl "grovehub/services/foundation/internal/app/accessor/infrastructure/impl"
	"grovehub/services/foundation/internal/app/bootstrap"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
	"grovehub/services/foundation/internal/app/bootstrap/helpers"
)

type builder struct {
	db     *gorm.DB
	events infrastructure.EventStore
}

var _ bootstrap.Builder = (*builder)(nil)

func New(logger *slog.Logger, db *gorm.DB, events infrastructure.EventStore) bootstrap.Builder {
	_ = logger
	return &builder{db: db, events: infrastructureimpl.NewEventStore(events)}
}

func (b *builder) Build() (bootstrap.Runtime, error) {
	if utils.IsNull(b.db) {
		return nil, constants.ErrDatabaseRequired
	}
	if utils.IsNull(b.events) {
		return nil, constants.ErrEventStoreRequired
	}
	if !helpers.ValidDatabase(b.db) {
		return nil, constants.ErrDatabaseInvalid
	}

	ctx, cancel := context.WithTimeout(context.Background(), constants.SchemaCheckTimeout)
	defer cancel()

	repositories := newRepositories(b.db)
	if err := repositories.checkSchema(ctx); err != nil {
		return nil, err
	}

	producer := b.newEvents()
	services := newServices(repositories, producer)
	controller := newController(services)

	return &runtime{
		controller: controller,
		client:     newClient(controller),
	}, nil
}
