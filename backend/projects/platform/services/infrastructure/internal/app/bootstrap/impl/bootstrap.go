// Package impl composes Infrastructure's messaging runtime like Foundation's builder.
package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/infrastructure/internal/app/constants/error"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	client "grovehub/services/infrastructure/client/messaging"
	bootstrap "grovehub/services/infrastructure/internal/app/bootstrap"
	config "grovehub/services/infrastructure/internal/app/config/messaging"
	mapperimpl "grovehub/services/infrastructure/internal/app/mappers/messaging/impl"
	eventstoreimpl "grovehub/services/infrastructure/internal/app/services/eventstore/impl"
	messagingservice "grovehub/services/infrastructure/internal/app/services/messaging"
	dispatch "grovehub/services/infrastructure/internal/app/services/messaging/operations/dispatch"
	validatorimpl "grovehub/services/infrastructure/internal/app/validators/messaging/impl"
)

type builder struct {
	settings config.Messaging
	db       *gorm.DB
	logger   *slog.Logger
}

var _ bootstrap.Builder = (*builder)(nil)

func New(settings config.Messaging, db *gorm.DB, logger *slog.Logger) bootstrap.Builder {
	return &builder{settings: settings, db: db, logger: logger}
}

type runtime struct {
	messagingClient client.MessagingClient
	eventStore      client.EventStore
	provider        messagingservice.Service
	dispatcher      *dispatch.Dispatcher
	stop            context.CancelFunc
	done            chan struct{}
	startOnce       sync.Once
	closeOnce       sync.Once
	closeErr        error
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (b *builder) Build() (bootstrap.Runtime, error) {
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
	store := eventstoreimpl.New(repository, validatorimpl.New(), mapperimpl.New())
	service, transport, err := b.newMessaging(store)
	if err != nil {
		return nil, err
	}
	client := b.newClient(service)
	return &runtime{messagingClient: client, eventStore: store, provider: service, dispatcher: b.newEvents(repository, transport)}, nil
}

func (module *runtime) MessagingClient() client.MessagingClient { return module.messagingClient }
func (module *runtime) EventStore() client.EventStore           { return module.eventStore }

func (*runtime) Routes() platformbootstrap.Routes { return nil }
func (module *runtime) Start(ctx context.Context) error {
	module.startOnce.Do(func() {
		workerCtx, cancel := context.WithCancel(ctx)
		module.stop = cancel
		module.done = make(chan struct{})
		go func() {
			defer close(module.done)
			module.dispatcher.Run(workerCtx, time.Second)
		}()
	})
	return nil
}
func (module *runtime) Ready(ctx context.Context) error { return module.provider.Health(ctx) }

func (module *runtime) Close(context.Context) error {
	module.closeOnce.Do(func() {
		if module.stop != nil {
			module.stop()
			<-module.done
		}
		module.closeErr = module.provider.Close()
	})
	return module.closeErr
}
