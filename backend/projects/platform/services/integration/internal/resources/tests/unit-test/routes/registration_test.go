package routes_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformgateway "grovehub/libs/platform/gateway"
	"grovehub/libs/platform/session"
	connectionprotected "grovehub/services/integration/internal/app/controller/connection/protected"
	connectionpublic "grovehub/services/integration/internal/app/controller/connection/public"
	mailrestricted "grovehub/services/integration/internal/app/controller/mail/restricted"
	providerrestricted "grovehub/services/integration/internal/app/controller/provider/restricted"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
	integrationroutes "grovehub/services/integration/internal/app/routes"
	integrationsecurity "grovehub/services/integration/internal/app/services/security/impl"
)

type routeControllers struct{ webhookCalls int }

func (*routeControllers) Create(http.ResponseWriter, *http.Request)                    {}
func (*routeControllers) Get(http.ResponseWriter, *http.Request)                       {}
func (*routeControllers) List(http.ResponseWriter, *http.Request)                      {}
func (*routeControllers) Disconnect(http.ResponseWriter, *http.Request)                {}
func (*routeControllers) BeginOAuth(http.ResponseWriter, *http.Request)                {}
func (*routeControllers) RunTest(http.ResponseWriter, *http.Request)                   {}
func (*routeControllers) ListTests(http.ResponseWriter, *http.Request)                 {}
func (*routeControllers) Watch(http.ResponseWriter, *http.Request)                     {}
func (*routeControllers) ConfigureSystemMailSender(http.ResponseWriter, *http.Request) {}
func (*routeControllers) ExecuteAction(http.ResponseWriter, *http.Request)             {}
func (*routeControllers) FinishOAuth(http.ResponseWriter, *http.Request)               {}
func (*routeControllers) Providers(http.ResponseWriter, *http.Request)                 {}
func (*routeControllers) Provider(http.ResponseWriter, *http.Request)                  {}
func (controller *routeControllers) GmailPush(w http.ResponseWriter, _ *http.Request) {
	controller.webhookCalls++
	w.WriteHeader(http.StatusNoContent)
}
func (*routeControllers) Search(http.ResponseWriter, *http.Request) {}

var _ connectionprotected.ConnectionController = (*routeControllers)(nil)
var _ connectionpublic.ConnectionController = (*routeControllers)(nil)
var _ providerrestricted.ProviderController = (*routeControllers)(nil)
var _ webhookrestricted.WebhookController = (*routeControllers)(nil)
var _ mailrestricted.MailReconciliationController = (*routeControllers)(nil)

type routeSessionVerifier struct{}

func (routeSessionVerifier) VerifyAccess(context.Context, string) (session.Principal, error) {
	return session.Principal{}, nil
}

type routeAuthorizer struct{}

func (routeAuthorizer) AuthorizeProtectedRoute(context.Context, string) error { return nil }

type routePushVerifier struct{ expected string }

func (verifier routePushVerifier) Verify(_ context.Context, credential string) error {
	if credential != verifier.expected {
		return errors.New("provider credential rejected")
	}
	return nil
}

func TestGeneratedPlatformRoutesCollectAndConstructGateway(t *testing.T) {
	controllers := &routeControllers{}
	registered := integrationroutes.PlatformRoutes(controllers, controllers, controllers, controllers, controllers)
	pushVerifier := routePushVerifier{expected: "Bearer provider-valid"}
	routeVerifier := integrationsecurity.NewRouteVerifier(true, pushVerifier, nil, nil)
	registered = integrationroutes.WithAliases(registered, routeVerifier.VerifyRouteWorkload)
	if err := platformbootstrap.ValidateRoutes(registered); err != nil {
		t.Fatalf("actual annotation route collection failed validation: %v", err)
	}
	gateway, err := platformgateway.New(platformgateway.Config{Routes: registered, Sessions: routeSessionVerifier{}, Authorize: routeAuthorizer{}})
	if err != nil {
		t.Fatalf("Gateway construction from generated route collection failed: %v", err)
	}
	var gmail platformbootstrap.Route
	for _, route := range registered {
		if route.Pattern == "/integrations/restricted/webhooks/gmail" {
			gmail = route
			break
		}
	}
	if gmail.Handler == nil || !gmail.Policy.RequireProvider || gmail.WorkloadVerifier == nil {
		t.Fatalf("generated Gmail route lacks provider policy or owner verifier: %+v", gmail)
	}
	externalResponse := httptest.NewRecorder()
	gateway.External().ServeHTTP(externalResponse, httptest.NewRequest(http.MethodPost, gmail.Pattern, nil))
	if externalResponse.Code != http.StatusNotFound || controllers.webhookCalls != 0 {
		t.Fatalf("browser surface exposed restricted webhook: status/calls=%d/%d", externalResponse.Code, controllers.webhookCalls)
	}
	internalResponse := httptest.NewRecorder()
	internalRequest := httptest.NewRequest(http.MethodPost, gmail.Pattern, nil)
	internalRequest.Header.Set("Authorization", "Bearer provider-valid")
	gateway.Internal().ServeHTTP(internalResponse, internalRequest)
	if internalResponse.Code != http.StatusNoContent || controllers.webhookCalls != 1 {
		t.Fatalf("valid provider webhook status/calls=%d/%d", internalResponse.Code, controllers.webhookCalls)
	}
	invalidResponse := httptest.NewRecorder()
	invalidRequest := httptest.NewRequest(http.MethodPost, gmail.Pattern, nil)
	invalidRequest.Header.Set("Authorization", "Bearer invalid")
	gateway.Internal().ServeHTTP(invalidResponse, invalidRequest)
	if invalidResponse.Code != http.StatusForbidden || controllers.webhookCalls != 1 {
		t.Fatalf("invalid provider webhook reached handler: status/calls=%d/%d", invalidResponse.Code, controllers.webhookCalls)
	}
}
