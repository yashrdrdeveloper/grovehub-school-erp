// Package impl assembles Integration without exposing its repositories/providers.
package impl

import (
	"context"
	"encoding/base64"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"gorm.io/gorm"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/gateway/workload/delegation"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	identityaccessor "grovehub/services/integration/internal/app/accessor/identity"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	infrastructureimpl "grovehub/services/integration/internal/app/accessor/infrastructure/impl"
	registryaccessor "grovehub/services/integration/internal/app/accessor/registry"
	gmail "grovehub/services/integration/internal/app/adapters/mail/gmail"

	messaging "grovehub/services/infrastructure/client/messaging"
	integrationclient "grovehub/services/integration/client/connection"
	mailcontract "grovehub/services/integration/client/mail"
	clientprincipal "grovehub/services/integration/client/principal"
	bootstrap "grovehub/services/integration/internal/app/bootstrap"
	bootstrapconstants "grovehub/services/integration/internal/app/bootstrap/constants"
	integrationconfig "grovehub/services/integration/internal/app/config"
	integrationconstants "grovehub/services/integration/internal/app/constants"
	authorizationconstants "grovehub/services/integration/internal/app/constants/authorization"
	connectionprotected "grovehub/services/integration/internal/app/controller/connection/protected"
	connectionpublic "grovehub/services/integration/internal/app/controller/connection/public"
	mailcontroller "grovehub/services/integration/internal/app/controller/mail/restricted"
	mailcontrollerimpl "grovehub/services/integration/internal/app/controller/mail/restricted/impl"
	providerrestricted "grovehub/services/integration/internal/app/controller/provider/restricted"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
	"grovehub/services/integration/internal/app/routes"
	connectionservice "grovehub/services/integration/internal/app/services/connection"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
	connectionvalidatorimpl "grovehub/services/integration/internal/app/validators/connection/impl"
)

type builder struct {
	logger              *slog.Logger
	db                  *gorm.DB
	messaging           messaging.MessagingClient
	publisher           infrastructure.Publisher
	eventStore          infrastructure.EventStore
	devAuth             integrationconfig.DevAuth
	registry            registryaccessor.Accessor
	identity            identityaccessor.Accessor
	connectionValidator connectionvalidator.ConnectionValidator
}

var _ bootstrap.Builder = (*builder)(nil)

func New(input bootstrap.Dependencies) bootstrap.Builder {
	b := &builder{
		logger:              input.Logger,
		db:                  input.DB,
		messaging:           input.Events,
		publisher:           infrastructureimpl.NewPublisher(input.Events),
		eventStore:          infrastructureimpl.NewEventStore(input.EventStore),
		devAuth:             input.DevAuth,
		registry:            input.Registry,
		identity:            input.Identity,
		connectionValidator: connectionvalidatorimpl.NewConnectionValidator(),
	}
	return b
}

type runtime struct {
	logger              *slog.Logger
	connectionPublic    connectionpublic.ConnectionController
	connectionProtected connectionprotected.ConnectionController
	providerPublic      providerrestricted.ProviderController
	webhookRestricted   webhookrestricted.WebhookController
	mailRestricted      mailcontroller.MailReconciliationController
	client              integrationclient.Client
	mailClient          mailcontract.Client
	webhookVerifier     webhookrestricted.PushVerifier
	webhookEnabled      bool
	registry            authorization.Verifier
	identity            identityaccessor.Accessor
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
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresADatabaseMessage)
	}
	if b.messaging == nil {
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresInfrastructureMessagingMessage)
	}
	if b.eventStore == nil {
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresAnInfrastructureEventStoreMessage)
	}
	if b.identity == nil {
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresIdentitySessionVerificationMessage)
	}
	if b.registry == nil || b.registry.Authorization() == nil || b.registry.TenantState() == nil {
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresRegistryAuthorizationAndTenantStateMessage)
	}
	if b.logger == nil {
		b.logger = slog.Default()
	}
	if b.devAuth.Enabled {
		b.logger.Warn(bootstrapconstants.DevelopmentAuthenticationWarning)
	}
	adapters, err := b.newAdapters()
	if err != nil {
		return nil, err
	}
	eventProducer := b.newEvents()
	connections, providerService, err := b.newServices(adapters, eventProducer)
	if err != nil {
		return nil, err
	}
	webhookVerifier := gmail.NewPushVerifier(adapters.push.Audience, adapters.push.ServiceAccount)
	connectionsPublic, connectionsProtected, providersPublic, webhooksRestricted := b.newRoutes(connections, providerService, adapters.push, webhookVerifier, gmail.DecodePush)
	client := b.newClient(connections, providerService)
	mailClient := NewMailClient(b.db)
	mailRoute := mailcontrollerimpl.New(mailClient)
	return &runtime{logger: b.logger, connectionPublic: connectionsPublic, connectionProtected: connectionsProtected, providerPublic: providersPublic, webhookRestricted: webhooksRestricted, mailRestricted: mailRoute, client: client, mailClient: mailClient, webhookVerifier: webhookVerifier, webhookEnabled: adapters.push.Enabled(), connections: connections, renewalEnabled: adapters.push.Enabled() && adapters.gmail != nil, registry: b.registry.Authorization(), identity: b.identity}, nil
}

func (module *runtime) Routes() platformbootstrap.Routes {
	registered := routes.PlatformRoutes(module.connectionPublic, module.connectionProtected, module.providerPublic, module.webhookRestricted, module.mailRestricted)
	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = module.verifyRouteWorkload
		}
	}
	aliases := make(platformbootstrap.Routes, 0, len(registered))
	for _, route := range registered {
		legacy := route
		switch {
		case strings.HasPrefix(route.Pattern, "/integrations/public/"):
			legacy.Pattern = strings.Replace(route.Pattern, "/integrations/public/", "/integrations/restricted/", 1)
		case strings.HasPrefix(route.Pattern, "/integrations/protected/"):
			legacy.Pattern = strings.Replace(route.Pattern, "/integrations/protected/", "/integrations/restricted/", 1)
		default:
			continue
		}
		legacy.Access = platformbootstrap.Restricted
		legacy.Exposure = platformbootstrap.Internal
		legacy.Policy.RequireWorkload = true
		legacy.Policy.RequireAuthorization = false
		legacy.WorkloadVerifier = module.verifyRouteWorkload
		aliases = append(aliases, legacy)
	}
	return append(registered, aliases...)
}

func (module *runtime) Client() integrationclient.Client { return module.client }

func (module *runtime) MailClient() mailcontract.Client { return module.mailClient }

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
	if ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil ||
		!module.webhookEnabled || module.webhookVerifier == nil ||
		request.Method != http.MethodPost ||
		request.URL.Path != integrationconstants.GmailWebhookPath || request.URL.RawPath != "" ||
		request.URL.RawQuery != "" || request.URL.ForceQuery ||
		len(request.Header.Values(integrationconstants.CookieHeader)) != 0 ||
		len(request.Header.Values(integrationconstants.IdentityProofHeader)) != 0 ||
		len(request.Header.Values(integrationconstants.ProjectIDHeader)) != 0 {
		return nil, errors.New(errorconstants.UnrecognizedRestrictedWorkloadMessage)
	}
	if err := module.webhookVerifier.Verify(ctx, request.Header.Get(integrationconstants.AuthorizationHeader)); err != nil {
		return nil, err
	}
	return ctx, nil
}

func (module *runtime) verifyRouteWorkload(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if policy.Capability == "" {
		return module.VerifyWorkload(ctx, request)
	}
	if ctx == nil || ctx.Err() != nil || request == nil || request.URL == nil || module.registry == nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	if request.URL.RawPath != "" || request.URL.ForceQuery {
		return nil, coregateway.ErrWorkloadDenied
	}
	if policy.Capability == authorizationconstants.OAuthCallbackCapability {
		return module.verifyOAuthCallback(ctx, request)
	}
	if policy.Capability == "integration.mail.reconciliation.read" {
		if request.Method != http.MethodPost || request.URL.Path != "/integrations/restricted/mail/reconciliation/search" ||
			request.Pattern != "POST /integrations/restricted/mail/reconciliation/search" || request.URL.RawQuery != "" ||
			len(request.Header.Values("X-GH-Project-ID")) != 0 {
			return nil, coregateway.ErrWorkloadDenied
		}
		return module.authorizeWorkload(ctx, request, scope.Target{Level: scope.Platform}, policy.Capability, true)
	}
	if policy.Capability == "internal.integration.catalog.read" {
		if request.Method != http.MethodGet || request.URL.Path != "/integrations/restricted/providers" ||
			request.Pattern != "GET /integrations/restricted/providers" || request.URL.RawQuery != "" ||
			(request.Body != nil && request.Body != http.NoBody) || request.ContentLength != 0 || len(request.TransferEncoding) != 0 ||
			len(request.Header.Values("X-GH-Project-ID")) != 0 || len(request.Header.Values("Cookie")) != 0 {
			return nil, coregateway.ErrWorkloadDenied
		}
		proof := request.Header.Values("X-GH-Identity-Proof")
		if len(proof) == 0 {
			return module.authorizeWorkload(ctx, request, scope.Target{Level: scope.Platform}, policy.Capability, false)
		}
		return module.verifyActorWorkload(ctx, request, "integration.providers")
	}
	if policy.RequireActor {
		return module.verifyActorWorkload(ctx, request, policy.Capability)
	}
	var target scope.Target
	switch scope.Level(policy.TargetScope) {
	case scope.Platform:
		target.Level = scope.Platform
	case scope.Project:
		target.Level = scope.Project
		if policy.TargetProjectSource != "" {
			target.ProjectID = request.PathValue(policy.TargetProjectSource)
		} else {
			values := request.Header.Values("X-GH-Project-ID")
			if len(values) == 1 {
				target.ProjectID = values[0]
			}
		}
	case scope.Tenant:
		target.Level = scope.Tenant
		if policy.TargetProjectSource != "" {
			target.ProjectID = request.PathValue(policy.TargetProjectSource)
		}
		if policy.TargetTenantSource != "" {
			target.TenantID = request.PathValue(policy.TargetTenantSource)
		}
		if target.ProjectID == "" {
			values := request.Header.Values("X-GH-Project-ID")
			if len(values) == 1 {
				target.ProjectID = values[0]
			}
		}
		if target.TenantID == "" {
			values := request.Header.Values("X-GH-Tenant-ID")
			if len(values) == 1 {
				target.TenantID = values[0]
			}
		}
	default:
		return nil, coregateway.ErrWorkloadDenied
	}
	return module.authorizeWorkload(ctx, request, target, policy.Capability, false)
}

func (module *runtime) verifyActorWorkload(ctx context.Context, request *http.Request, capability string) (context.Context, error) {
	if request.URL.RawQuery != "" || request.URL.ForceQuery || request.URL.RawPath != "" ||
		len(request.Header.Values("X-GH-Project-ID")) != 0 {
		return nil, coregateway.ErrWorkloadDenied
	}
	actors := module.identity.AccessVerifier()
	if actors == nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	verified, err := delegation.Verify(ctx, request, module.registry, actors, capability, func(_ context.Context, actor session.Principal, _ string) error {
		if actor.TenantID == "" || actor.PersonGID == "" {
			return coregateway.ErrWorkloadDenied
		}
		return nil
	})
	if err != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	actor, ok := session.PrincipalFrom(verified)
	if !ok || actor.TenantID == "" || actor.PersonGID == "" {
		return nil, coregateway.ErrWorkloadDenied
	}
	return clientprincipal.WithVerifiedPrincipal(verified, clientprincipal.VerifiedPrincipal{TenantID: actor.TenantID, ActorGID: actor.PersonGID}), nil
}

func (module *runtime) verifyOAuthCallback(ctx context.Context, request *http.Request) (context.Context, error) {
	if request.Method != http.MethodGet || request.URL.RawPath != "" ||
		(request.Pattern != integrationconstants.OAuthPublicCallbackRoutePattern &&
			request.Pattern != integrationconstants.OAuthRestrictedCallbackRoutePattern) ||
		(request.URL.Path != integrationconstants.OAuthPublicGmailCallbackPath &&
			request.URL.Path != integrationconstants.OAuthPublicOutlookCallbackPath &&
			request.URL.Path != integrationconstants.OAuthRestrictedGmailCallbackPath &&
			request.URL.Path != integrationconstants.OAuthRestrictedOutlookCallbackPath) {
		return nil, coregateway.ErrWorkloadDenied
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil || len(query) != integrationconstants.OAuthCallbackQueryParameterCount || len(query[integrationconstants.OAuthCodeQuery]) != integrationconstants.OAuthSingleQueryValueCount || len(query[integrationconstants.OAuthStateQuery]) != integrationconstants.OAuthSingleQueryValueCount ||
		len(query.Get(integrationconstants.OAuthCodeQuery)) == 0 || len(query.Get(integrationconstants.OAuthCodeQuery)) > integrationconstants.OAuthCallbackCodeMaximumBytes {
		return nil, coregateway.ErrWorkloadDenied
	}
	state, err := base64.RawURLEncoding.Strict().DecodeString(query.Get(integrationconstants.OAuthStateQuery))
	if err != nil || len(state) != integrationconstants.OAuthCallbackStateBytes {
		return nil, coregateway.ErrWorkloadDenied
	}
	project, ok := delegation.SingleSecret(request.Header.Values(integrationconstants.ProjectIDHeader))
	if !ok || utils.ValidateUUID(project) != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	target := scope.Target{Level: scope.Project, ProjectID: project}
	verified, err := authorization.AuthorizeHTTP(ctx, request, module.registry, authorization.HTTPPolicy{Target: target, Capability: authorizationconstants.OAuthCallbackCapability})
	if err != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	execution, err := scope.Require(verified, target, authorizationconstants.OAuthCallbackCapability)
	if err != nil || execution.CallerProjectID != project {
		return nil, coregateway.ErrWorkloadDenied
	}
	request.Header.Del(integrationconstants.ProjectIDHeader)
	return verified, nil
}

func (module *runtime) authorizeWorkload(ctx context.Context, request *http.Request, target scope.Target, capability string, requirePlatformCaller bool) (context.Context, error) {
	verified, err := authorization.AuthorizeHTTP(ctx, request, module.registry, authorization.HTTPPolicy{Target: target, Capability: capability})
	if err != nil {
		return nil, coregateway.ErrWorkloadDenied
	}
	execution, err := scope.Require(verified, target, capability)
	if err != nil || execution.PrincipalType != scope.Workload ||
		(requirePlatformCaller && execution.CallerProjectID != "") {
		return nil, coregateway.ErrWorkloadDenied
	}
	return verified, nil
}
