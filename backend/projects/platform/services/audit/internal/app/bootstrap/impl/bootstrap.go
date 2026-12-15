package impl

import (
	"context"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"log/slog"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	"grovehub/services/audit/internal/app/accessor/identity"
	identityimpl "grovehub/services/audit/internal/app/accessor/identity/impl"
	"grovehub/services/audit/internal/app/bootstrap"
	"grovehub/services/audit/internal/app/bootstrap/constants"

	"grovehub/services/audit/internal/app/bootstrap/helpers"
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/routes"
	monitoringimpl "grovehub/services/audit/internal/app/services/monitoring/impl"
	securityimpl "grovehub/services/audit/internal/app/services/security/impl"
	"grovehub/services/infrastructure/client/messaging"
)

type composition struct {
	logger        *slog.Logger
	db            *gorm.DB
	messaging     messaging.MessagingClient
	identity      identity.Accessor
	authorization authorization.Verifier
}

func Build(ctx context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
	b := &composition{logger: input.Logger, db: input.DB, messaging: input.Events,
		identity:      identityimpl.New(input.Identity, input.PermissionRegistrar, input.IdentityVerifier),
		authorization: input.Authorization,
	}
	if ctx == nil {
		return nil, context.Canceled
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !helpers.ValidDatabase(b.db) || utils.IsNull(b.messaging) || utils.IsNull(b.identity) || utils.IsNull(b.identity.AccessVerifier()) || utils.IsNull(b.authorization) {
		return nil, coreerrors.NewError(constants.DependenciesRequired)
	}

	logger := b.logger
	if utils.IsNull(logger) {
		logger = slog.Default()
	}

	repositories := newRepositories(b.db)
	if err := repositories.checkSchema(ctx); err != nil {
		return nil, err
	}
	if err := registerPermissions(ctx, b.identity); err != nil {
		return nil, err
	}

	services := newServices(repositories, b.identity, coredatabase.NewUnitOfWork(b.db))
	controller := newActivityController(services.activity)
	restrictedControllers := newRestrictedControllers(repositories.restrictedRepositories, b.authorization)
	monitor, err := monitoringimpl.New([]string{events.ActivityTopic})
	if err != nil {
		return nil, coreerrors.Wrap(constants.MonitoringFailed, err)
	}

	module := &runtime{
		controllers: routes.Controllers{Activity: controller, ProjectActivity: restrictedControllers.ProjectActivity, Receipt: restrictedControllers.Receipt},
		monitor:     monitor, routeVerifier: securityimpl.NewRouteVerifier(b.authorization, b.identity),
		workers: newWorkers(b.db, b.messaging, services.consumer, monitor, logger),
	}
	return module, nil
}

// NewBootstrap returns the service's typed construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
