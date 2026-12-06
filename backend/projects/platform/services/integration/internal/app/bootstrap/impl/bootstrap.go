// Package impl assembles Integration without exposing its repositories/providers.
package impl

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"

	"gorm.io/gorm"

	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	infrastructureimpl "grovehub/services/integration/internal/app/accessor/infrastructure/impl"
	gmail "grovehub/services/integration/internal/app/externalService/mail/gmail"

	messaging "grovehub/services/infrastructure/client/messaging"
	integrationclient "grovehub/services/integration/client/connection"
	mailclient "grovehub/services/integration/client/mail"
	bootstrap "grovehub/services/integration/internal/app/bootstrap"
	mailclientimpl "grovehub/services/integration/internal/app/client/mail/impl"
	integrationconfig "grovehub/services/integration/internal/app/config"
	connectionprotected "grovehub/services/integration/internal/app/controller/connection/protected"
	connectionpublic "grovehub/services/integration/internal/app/controller/connection/public"
	mailcontroller "grovehub/services/integration/internal/app/controller/mail/restricted"
	mailcontrollerimpl "grovehub/services/integration/internal/app/controller/mail/restricted/impl"
	providerpublic "grovehub/services/integration/internal/app/controller/provider/public"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
	"grovehub/services/integration/internal/app/routes"
	connectionservice "grovehub/services/integration/internal/app/services/connection"
	mailservice "grovehub/services/integration/internal/app/services/mail/impl"
)

type builder struct {
	logger      *slog.Logger
	db          *gorm.DB
	messaging   messaging.MessagingClient
	publisher   infrastructure.Publisher
	eventStore  infrastructure.EventStore
	lookupCount int
	devAuth     integrationconfig.DevAuth
	tenantState session.TenantStateLookup
	mailJobs    mailclient.JobReader
}

var _ bootstrap.Builder = (*builder)(nil)

func New(input bootstrap.Dependencies) bootstrap.Builder {
	b := &builder{
		logger:      input.Logger,
		db:          input.DB,
		messaging:   input.Events,
		publisher:   infrastructureimpl.NewPublisher(input.Events),
		eventStore:  infrastructureimpl.NewEventStore(input.EventStore),
		devAuth:     input.DevAuth,
		mailJobs:    input.MailJobs,
		lookupCount: len(input.TenantState),
	}
	if len(input.TenantState) == 1 {
		b.tenantState = input.TenantState[0]
	}
	return b
}

type runtime struct {
	logger              *slog.Logger
	connectionPublic    connectionpublic.ConnectionController
	connectionProtected connectionprotected.ConnectionController
	providerPublic      providerpublic.ProviderController
	webhookRestricted   webhookrestricted.WebhookController
	mailRestricted      mailcontroller.MailReconciliationController
	client              integrationclient.Client
	webhookVerifier     *gmail.PushVerifier
	webhookEnabled      bool
	connections         connectionservice.ConnectionService
	renewalEnabled      bool
	stop                context.CancelFunc
	done                chan struct{}
	startOnce           sync.Once
	closeOnce           sync.Once
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (b *builder) Build() (bootstrap.Runtime, error) {
	if b.db == nil {
		return nil, errors.New("integration bootstrap requires a database")
	}
	if b.messaging == nil {
		return nil, errors.New("integration bootstrap requires Infrastructure messaging")
	}
	if b.mailJobs == nil {
		return nil, errors.New("integration bootstrap requires the invitation delivery reader until Communication replaces reconciliation")
	}
	if b.eventStore == nil {
		return nil, errors.New("integration bootstrap requires an Infrastructure event store")
	}
	if b.lookupCount > 1 || (b.lookupCount == 1 && b.tenantState == nil) {
		return nil, errors.New("integration bootstrap received invalid tenant lookup configuration")
	}
	if b.logger == nil {
		b.logger = slog.Default()
	}
	if b.devAuth.Enabled {
		b.logger.Warn("Integration development authentication bypass enabled for loopback clients only; never enable in production")
	}
	providers, err := b.newProviders()
	if err != nil {
		return nil, err
	}
	eventProducer := b.newEvents()
	connections, providerService, err := b.newServices(providers, eventProducer)
	if err != nil {
		return nil, err
	}
	connectionsPublic, connectionsProtected, providersPublic, webhooksRestricted := b.newRoutes(connections, providerService, providers.push)
	client := b.newClient(connections, providerService)
	mailClient := mailclientimpl.NewMailClient(mailservice.New(b.db, b.mailJobs))
	mailRoute := mailcontrollerimpl.New(mailClient)
	return &runtime{logger: b.logger, connectionPublic: connectionsPublic, connectionProtected: connectionsProtected, providerPublic: providersPublic, webhookRestricted: webhooksRestricted, mailRestricted: mailRoute, client: client, webhookVerifier: gmail.NewPushVerifier(providers.push.Audience, providers.push.ServiceAccount), webhookEnabled: providers.push.Enabled(), connections: connections, renewalEnabled: providers.push.Enabled() && providers.gmail != nil}, nil
}

func (module *runtime) Routes() platformbootstrap.Routes {
	return routes.PlatformRoutes(module.connectionPublic, module.connectionProtected, module.providerPublic, module.webhookRestricted, module.mailRestricted)
}

func (module *runtime) Client() integrationclient.Client { return module.client }

func (module *runtime) Ready(context.Context) error { return nil }
func (module *runtime) Close(context.Context) error {
	module.closeOnce.Do(func() {
		if module.stop != nil {
			module.stop()
		}
		if module.done != nil {
			<-module.done
		}
	})
	return nil
}

var _ coregateway.WorkloadVerifier = (*runtime)(nil)

// VerifyWorkload authenticates the configured Gmail Pub/Sub push caller.
// Other restricted paths fail closed until an explicit workload strategy exists.
func (module *runtime) VerifyWorkload(ctx context.Context, request *http.Request) (context.Context, error) {
	if !module.webhookEnabled || module.webhookVerifier == nil ||
		request.Method != http.MethodPost ||
		request.URL.Path != "/integrations/restricted/webhooks/gmail" {
		return nil, errors.New("unrecognized restricted workload")
	}
	if err := module.webhookVerifier.Verify(ctx, request.Header.Get("Authorization")); err != nil {
		return nil, err
	}
	return ctx, nil
}
