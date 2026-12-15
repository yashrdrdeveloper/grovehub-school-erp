package impl

import (
	"context"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	integrationclient "grovehub/services/integration/client/connection"
	mailcontract "grovehub/services/integration/client/mail"
	"grovehub/services/integration/internal/app/bootstrap"
	connectionprotected "grovehub/services/integration/internal/app/controller/connection/protected"
	connectionpublic "grovehub/services/integration/internal/app/controller/connection/public"
	mailcontroller "grovehub/services/integration/internal/app/controller/mail/restricted"
	providerrestricted "grovehub/services/integration/internal/app/controller/provider/restricted"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
	servicehelpers "grovehub/services/integration/internal/app/services/security/impl"
	"net/http"
)

func (module *runtime) Start(startup, workers context.Context) error {
	if err := startup.Err(); err != nil {
		return err
	}
	return module.lifecycle.Start(workers, module.workers...)
}

func (module *runtime) Client() integrationclient.Client { return module.client }

func (module *runtime) MailClient() mailcontract.Client { return module.mailClient }

func (module *runtime) Ready(ctx context.Context) error {
	return module.lifecycle.Ready(ctx, len(module.workers) > 0)
}
func (module *runtime) Close(ctx context.Context) error {
	return module.lifecycle.Close(ctx, nil)
}

func (module *runtime) VerifyWorkload(ctx context.Context, request *http.Request) (context.Context, error) {
	return module.routeVerifier.VerifyWorkload(ctx, request)
}

type runtime struct {
	connectionPublic    connectionpublic.ConnectionController
	connectionProtected connectionprotected.ConnectionController
	providerPublic      providerrestricted.ProviderController
	webhookRestricted   webhookrestricted.WebhookController
	mailRestricted      mailcontroller.MailReconciliationController
	client              integrationclient.Client
	mailClient          mailcontract.Client
	routeVerifier       *servicehelpers.RouteVerifier

	workers []func(context.Context)

	lifecycle platformbootstrap.Workers
}

var _ bootstrap.Runtime = (*runtime)(nil)
