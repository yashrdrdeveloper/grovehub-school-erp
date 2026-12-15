// Package impl composes Foundation's module dependencies behind Bootstrap.
package impl

import (
	"context"
	platformbootstrap "grovehub/libs/platform/bootstrap"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	"grovehub/services/foundation/internal/app/bootstrap"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
	"grovehub/services/foundation/internal/app/bootstrap/helpers"
	securityimpl "grovehub/services/foundation/internal/app/services/security/impl"
)

type composition struct {
	db            *gorm.DB
	events        infrastructure.EventStore
	authorization authorization.Verifier
}

func Build(ctx context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
	b := &composition{db: input.DB, events: input.Events, authorization: input.Authorization}
	if ctx == nil {
		return nil, context.Canceled
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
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

	schemaCtx, cancel := context.WithTimeout(ctx, constants.SchemaCheckTimeout)
	defer cancel()

	repositories := newRepositories(b.db)
	if err := repositories.checkSchema(schemaCtx); err != nil {
		return nil, err
	}

	producer := b.newEvents()
	services := newServices(repositories, producer)
	controller := newController(services)

	return &runtime{
		controller:    controller,
		client:        newClient(controller),
		routeVerifier: securityimpl.NewWorkloadVerifier(b.authorization),
	}, nil
}

// NewBootstrap returns the service's typed construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
