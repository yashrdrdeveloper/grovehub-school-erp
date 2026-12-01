package impl

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"gorm.io/gorm"
	coreerrors "grovehub/libs/core/errors"
	session "grovehub/libs/platform/session"

	"grovehub/services/audit/internal/app/bootstrap"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/bootstrap/helpers"
	eventhelpers "grovehub/services/audit/internal/app/events/consumers/activity/helpers"
	"grovehub/services/audit/internal/app/constants/events"
	protected "grovehub/services/audit/internal/app/controller/activity/protected"
	controllerimpl "grovehub/services/audit/internal/app/controller/activity/protected/impl"
	consumer "grovehub/services/audit/internal/app/events/consumers/activity"
	repository "grovehub/services/audit/internal/app/repository/activity/impl"
	rejection "grovehub/services/audit/internal/app/repository/rejection/impl"
	projectrepo "grovehub/services/audit/internal/app/repository/projectactivity/impl"
	receiptrepo "grovehub/services/audit/internal/app/repository/receipt/impl"
	"grovehub/services/audit/internal/app/routes"
	service "grovehub/services/audit/internal/app/services/activity/impl"
	"grovehub/services/audit/internal/app/services/monitoring"
	"grovehub/services/infrastructure/client/messaging"
)

type builder struct {
	logger    *slog.Logger
	db        *gorm.DB
	messaging messaging.MessagingClient
	access    session.ProtectedRouteAuthorizer
}

func New(logger *slog.Logger, db *gorm.DB, client messaging.MessagingClient, access session.ProtectedRouteAuthorizer) bootstrap.Bootstrap {
	return &builder{logger: logger, db: db, messaging: client, access: access}
}

type runtime struct {
	controller protected.ActivityController
	stop       context.CancelFunc
	wait       sync.WaitGroup
	once       sync.Once
	monitor    *monitoring.Monitor
}

func (b *builder) Build() (bootstrap.Runtime, error) {
	if b.db == nil || b.messaging == nil || b.access == nil {
		return nil, coreerrors.NewError(constants.DependenciesRequired)
	}

	if b.logger == nil {
		b.logger = slog.Default()
	}

	repo := repository.New(b.db)
	rejected := rejection.New(b.db)
	project := projectrepo.New(b.db)
	receipts := receiptrepo.New(b.db)
	if err := helpers.CheckSchema(helpers.SchemaChecks{
		Activity:        repo.Check,
		Rejection:       rejected.Check,
		EventReceipts:   repo.CheckEventReceipts,
		ProjectActivity: project.Check,
		MutationReceipt: receipts.Check,
	}); err != nil {
		return nil, err
	}

	handler := consumer.New(repo, rejected)
	monitor, err := monitoring.New(map[string]string{events.ActivityTopic: events.ActivityTopic})
	if err != nil {
		return nil, coreerrors.Wrap(constants.MonitoringFailed, err)
	}

	ctx, stop := context.WithCancel(context.Background())
	module := &runtime{
		controller: controllerimpl.New(service.New(repo, b.access)),
		stop:       stop,
		monitor:    monitor,
	}

	module.wait.Add(1)
	go module.probe(ctx, b.db, b.messaging)

	module.wait.Add(1)
	go module.consume(ctx, b.logger, b.messaging, handler, events.ActivityTopic)

	return module, nil
}

func (module *runtime) consume(ctx context.Context, logger *slog.Logger, client messaging.MessagingClient, handler *consumer.Consumer, topic string) {
	defer module.wait.Done()

	for ctx.Err() == nil {
		subscription := messaging.WithSubscriptionObserver(
			messaging.WithConsumerGroup(ctx, constants.ServiceName),
			func(ready bool) { module.monitor.Subscription(topic, ready) },
		)

		_ = client.Consume(subscription, topic, func(deliveryCtx context.Context, message messaging.Message) error {
			started := time.Now()
			outcome, err := handler.Process(deliveryCtx, eventhelpers.DeliveryType(message.Metadata), message)
			module.monitor.Delivery(deliveryCtx, topic, outcome, time.Since(started), err)

			if err != nil {
				logger.Warn("audit event not persisted", "topic", topic)
				return err
			}

			return nil
		})

		module.monitor.Subscription(topic, false)
		if ctx.Err() != nil {
			return
		}

		module.monitor.Interrupted(ctx, topic)
		logger.Warn("audit subscription interrupted", "topic", topic)

		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func (module *runtime) RegisterHTTP(mux *http.ServeMux) {
	routes.RegisterHTTP(mux, routes.Controllers{Activity: module.controller})
}

func (module *runtime) Close() {
	module.once.Do(func() {
		module.monitor.Close()
		module.stop()
		module.wait.Wait()
	})
}
