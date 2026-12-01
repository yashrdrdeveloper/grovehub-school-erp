package impl

import (
	"log/slog"

	"gorm.io/gorm"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/platform/session"
	"grovehub/services/audit/internal/app/bootstrap"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/services/monitoring"
	"grovehub/services/infrastructure/client/messaging"
)

type builder struct {
	logger    *slog.Logger
	db        *gorm.DB
	messaging messaging.MessagingClient
	access    session.ProtectedRouteAuthorizer
}

var _ bootstrap.Bootstrap = (*builder)(nil)

func New(logger *slog.Logger, db *gorm.DB, client messaging.MessagingClient, access session.ProtectedRouteAuthorizer) bootstrap.Bootstrap {
	return &builder{logger: logger, db: db, messaging: client, access: access}
}

func (b *builder) Build() (bootstrap.Runtime, error) {
	if b.db == nil || b.db.Config == nil || b.db.Statement == nil || b.messaging == nil || b.access == nil {
		return nil, coreerrors.NewError(constants.DependenciesRequired)
	}

	logger := b.logger
	if logger == nil {
		logger = slog.Default()
	}

	repositories := newRepositories(b.db)
	if err := repositories.checkSchema(); err != nil {
		return nil, err
	}

	services := newServices(repositories, b.access)
	controller := newActivityController(services.activity)
	monitor, err := monitoring.New(map[string]string{events.ActivityTopic: events.ActivityTopic})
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
