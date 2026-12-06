// Package impl composes Foundation's module dependencies behind Bootstrap.
package impl

import (
	"context"
	"errors"
	"log/slog"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	infrastructureimpl "grovehub/services/foundation/internal/app/accessor/infrastructure/impl"
	"grovehub/services/foundation/internal/app/bootstrap"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
	"grovehub/services/foundation/internal/app/bootstrap/helpers"
)

// NewOperatorPersonClient constructs Foundation's validated Person client for
// trusted operator workflows. It uses Foundation repositories and the shared
// transaction-bound Infrastructure event store, without starting HTTP workers.
func NewOperatorPersonClient(db *gorm.DB, events infrastructure.EventStore) (foundationclient.Client, error) {
	if utils.IsNull(db) || utils.IsNull(events) {
		return nil, errors.New("Foundation operator Person client requires database and event store")
	}
	ctx, cancel := context.WithTimeout(context.Background(), constants.SchemaCheckTimeout)
	defer cancel()
	repositories := newRepositories(db)
	if err := repositories.checkSchema(ctx); err != nil {
		return nil, err
	}
	b := &builder{db: db, events: infrastructureimpl.NewEventStore(events)}
	services := newServices(repositories, b.newEvents())
	return newClient(newController(services)), nil
}

type builder struct {
	db            *gorm.DB
	events        infrastructure.EventStore
	authorization authorization.Verifier
}

var _ bootstrap.Builder = (*builder)(nil)

func New(logger *slog.Logger, db *gorm.DB, events infrastructure.EventStore, verifier authorization.Verifier) bootstrap.Builder {
	_ = logger
	return &builder{db: db, events: infrastructureimpl.NewEventStore(events), authorization: verifier}
}

func (b *builder) Build() (bootstrap.Runtime, error) {
	if utils.IsNull(b.db) {
		return nil, constants.ErrDatabaseRequired
	}
	if utils.IsNull(b.events) {
		return nil, constants.ErrEventStoreRequired
	}
	if utils.IsNull(b.authorization) {
		return nil, constants.ErrAuthorizationRequired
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
		controller:    controller,
		client:        newClient(controller),
		authorization: b.authorization,
	}, nil
}
