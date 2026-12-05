package impl

import (
	"log/slog"

	"gorm.io/gorm"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/accessor/identity"
	"grovehub/services/audit/internal/app/bootstrap"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/bootstrap/helpers"
	"grovehub/services/audit/internal/app/constants/events"
	monitoringimpl "grovehub/services/audit/internal/app/services/monitoring/impl"
	"grovehub/services/infrastructure/client/messaging"
)

type builder struct {
	logger    *slog.Logger
	db        *gorm.DB
	messaging messaging.MessagingClient
	identity  identity.Accessor
}

var _ bootstrap.Bootstrap = (*builder)(nil)

func New(logger *slog.Logger, db *gorm.DB, client messaging.MessagingClient, identity identity.Accessor) bootstrap.Bootstrap {
	return &builder{logger: logger, db: db, messaging: client, identity: identity}
}

func (b *builder) Build() (bootstrap.Runtime, error) {
	if !helpers.ValidDatabase(b.db) || utils.IsNull(b.messaging) || utils.IsNull(b.identity) {
		return nil, coreerrors.NewError(constants.DependenciesRequired)
	}

	logger := b.logger
	if utils.IsNull(logger) {
		logger = slog.Default()
	}

	repositories := newRepositories(b.db)
	if err := repositories.checkSchema(); err != nil {
		return nil, err
	}

	services := newServices(repositories, b.identity)
	controller := newActivityController(services.activity)
	monitor, err := monitoringimpl.New([]string{events.ActivityTopic})
	if err != nil {
		return nil, coreerrors.Wrap(constants.MonitoringFailed, err)
	}

	module := &runtime{controller: controller, monitor: monitor}
	module.startWorkers(
		newProbeWorker(b.db, b.messaging, monitor),
		newConsumerWorker(logger, b.messaging, services.consumer, monitor),
	)
	return module, nil
}
