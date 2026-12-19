package controller_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformsession "grovehub/libs/platform/session"
	clientprincipal "grovehub/services/integration/client/principal"
	providerdescriptor "grovehub/services/integration/internal/app/adapters/dto"
	"grovehub/services/integration/internal/app/adapters/mail/gmail"
	integrationconfig "grovehub/services/integration/internal/app/config"
	protectedconnections "grovehub/services/integration/internal/app/controller/connection/restricted/impl"
	mailcontroller "grovehub/services/integration/internal/app/controller/mail/restricted/impl"
	providerscontroller "grovehub/services/integration/internal/app/controller/provider/restricted/impl"
	restrictedwebhooks "grovehub/services/integration/internal/app/controller/webhook/restricted/impl"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	providerresponse "grovehub/services/integration/internal/app/dto/provider"
	"grovehub/services/integration/internal/app/routes"
)

type serviceStub struct{}

type sessionPrincipalService struct {
	serviceStub
	tenant string
	actor  string
}

func (service *sessionPrincipalService) List(_ context.Context, tenant, actor string) ([]connectiondto.Connection, error) {
	service.tenant, service.actor = tenant, actor
	return nil, nil
}

type acceptingPushVerifier struct{ verified bool }

func (verifier *acceptingPushVerifier) Verify(context.Context, string) error {
	verifier.verified = true
	return nil
}

func (*serviceStub) Providers(context.Context) []providerdescriptor.Descriptor {
	return []providerdescriptor.Descriptor{{ID: "GMAIL"}}
}

func (*serviceStub) Provider(context.Context, string) (providerresponse.ProviderDetails, error) {
	return providerresponse.ProviderDetails{}, nil
}

func (*serviceStub) Create(context.Context, string, connectiondto.CreateConnection) (connectiondto.Connection, error) {
	return connectiondto.Connection{}, nil
}

func (*serviceStub) Get(context.Context, string, string) (connectiondto.Connection, error) {
	return connectiondto.Connection{}, nil
}

func (*serviceStub) List(context.Context, string, string) ([]connectiondto.Connection, error) {
	return nil, nil
}

func (*serviceStub) BeginOAuth(context.Context, string, string) (connectiondto.OAuthStart, error) {
	return connectiondto.OAuthStart{}, nil
}

func (*serviceStub) FinishOAuth(context.Context, string, string, string) (connectiondto.OAuthCompletion, error) {
	return connectiondto.OAuthCompletion{}, nil
}

func (*serviceStub) Watch(context.Context, string, string) (connectiondto.Watch, error) {
	return connectiondto.Watch{}, nil
}

func (*serviceStub) ProcessPush(context.Context, gmail.PushNotification) error {
	return nil
}

func (*serviceStub) RenewExpiring(context.Context) error {
	return nil
}

func (*serviceStub) RunTest(context.Context, string, string, string) (connectiondto.ConnectionTest, error) {
	return connectiondto.ConnectionTest{}, nil
}

func (*serviceStub) ListTests(context.Context, string, string) ([]connectiondto.ConnectionTest, error) {
	return nil, nil
}

func (*serviceStub) ExecuteAction(context.Context, string, string, providerdescriptor.Action, json.RawMessage) (any, error) {
	return nil, nil
}

func (*serviceStub) ExecuteSystemMail(context.Context, string, json.RawMessage) (any, error) {
	return nil, nil
}

func (*serviceStub) SendSystemMail(context.Context, string, connectiondto.SystemMailRequest) (connectiondto.SystemMailReceipt, error) {
	return connectiondto.SystemMailReceipt{Accepted: true}, nil
}

func (*serviceStub) ConfigureSystemMailSender(context.Context, string, string) error {
	return nil
}

func (*serviceStub) Disconnect(context.Context, string, string) (connectiondto.Connection, error) {
	return connectiondto.Connection{}, nil
}

var _ = Describe("Integration access-tier controllers", func() {
	var service *serviceStub

	BeforeEach(func() {
		service = &serviceStub{}
	})

	It("serves public provider discovery independently of connection ownership", func() {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/integrations/restricted/providers", nil)

		providerscontroller.NewProviderController(service).Providers(recorder, request)

		Expect(recorder.Code).To(Equal(http.StatusOK))
		Expect(recorder.Body.String()).To(ContainSubstring("GMAIL"))
	})

	It("denies protected operations without a gateway-verified principal", func() {
		controller := protectedconnections.New(service)
		for _, testCase := range []struct {
			path    string
			handler http.HandlerFunc
		}{
			{"/integrations/restricted/connections/abc/oauth/start", controller.BeginOAuth},
			{"/integrations/restricted/connections/abc/test", controller.RunTest},
			{"/integrations/restricted/connections/abc/tests", controller.ListTests},
			{"/integrations/restricted/connections/abc/actions/mail.send", controller.ExecuteAction},
			{"/integrations/restricted/connections/abc/watch", controller.Watch},
		} {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, testCase.path, nil)
			request.Header.Set("X-Tenant-ID", "forged")

			testCase.handler(recorder, request)

			Expect(recorder.Code).To(Equal(http.StatusForbidden), testCase.path)
		}
	})

	It("rejects a Gmail webhook without valid signed workload authorization", func() {
		configuration := integrationconfig.GmailPush{
			Topic:          "projects/test/topics/mail",
			Audience:       "https://example.test/push",
			ServiceAccount: "push@example.test",
		}
		controller := restrictedwebhooks.New(service, gmail.NewPushVerifier(configuration.Audience, configuration.ServiceAccount), gmail.DecodePush, configuration.Enabled())
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/integrations/restricted/webhooks/gmail", strings.NewReader("{}"))

		controller.GmailPush(recorder, request)

		Expect(recorder.Code).To(Equal(http.StatusUnauthorized))
	})

	It("verifies Gmail push authorization before decoding and acknowledges valid messages", func() {
		verifier := &acceptingPushVerifier{}
		controller := restrictedwebhooks.New(service, verifier, gmail.DecodePush, true)
		invalid := httptest.NewRecorder()
		controller.GmailPush(invalid, httptest.NewRequest(http.MethodPost, "/integrations/restricted/webhooks/gmail", strings.NewReader("{")))
		Expect(verifier.verified).To(BeTrue())
		Expect(invalid.Code).To(Equal(http.StatusBadRequest))

		body := `{"message":{"data":"eyJlbWFpbEFkZHJlc3MiOiJ1c2VyQGV4YW1wbGUudGVzdCIsImhpc3RvcnlJZCI6IjEyMyJ9"}}`
		valid := httptest.NewRecorder()
		controller.GmailPush(valid, httptest.NewRequest(http.MethodPost, "/integrations/restricted/webhooks/gmail", strings.NewReader(body)))
		Expect(valid.Code).To(Equal(http.StatusNoContent))
	})

	It("declares Platform endpoints with their access and exposure metadata", func() {
		platformRoutes := routes.PlatformRoutes(
			protectedconnections.New(service),
			providerscontroller.NewProviderController(service),
			restrictedwebhooks.New(service, gmail.NewPushVerifier("", ""), gmail.DecodePush, false),
			mailcontroller.New(nil),
		)
		Expect(len(platformRoutes)).To(Equal(15), "Integration route descriptors include the specialized Gmail push route")
		want := map[string]string{
			"GET /integrations/restricted/providers":                             "RESTRICTED/INTERNAL",
			"GET /integrations/restricted/providers/{provider}":                  "RESTRICTED/INTERNAL",
			"GET /integrations/restricted/connections/oauth/{provider}/callback": "RESTRICTED/INTERNAL",
			"POST /integrations/restricted/connections":                          "RESTRICTED/INTERNAL",
			"POST /integrations/restricted/webhooks/gmail":                       "RESTRICTED/INTERNAL",
			"POST /integrations/restricted/mail/reconciliation/search":           "RESTRICTED/INTERNAL",
		}
		for _, route := range platformRoutes {
			key := route.Method + " " + route.Pattern
			if route.Handler == nil {
				Fail("route has no handler: " + key)
			}
			if expected, ok := want[key]; ok {
				actual := string(route.Access) + "/" + string(route.Exposure)
				Expect(actual).To(Equal(expected), key)
				delete(want, key)
			}
			if strings.HasSuffix(route.Pattern, "/providers") {
				Expect(route.Policy.RequireWorkload).To(BeTrue(), key)
				Expect(route.Policy.RequireActor).To(BeFalse(), key)
			}
			if strings.HasSuffix(route.Pattern, "/providers/{provider}") {
				Expect(route.Policy.RequireWorkload).To(BeTrue(), key)
				Expect(route.Policy.RequireActor).To(BeTrue(), key)
			}
			if strings.HasSuffix(route.Pattern, "/callback") {
				Expect(route.Policy.RequireWorkload).To(BeTrue(), key)
			}
			if route.Pattern == "/integrations/restricted/webhooks/gmail" {
				Expect(route.Policy.RequireWorkload).To(BeTrue(), key)
				Expect(route.Policy.RequireActor).To(BeFalse(), key)
				Expect(route.Policy.Capability).To(BeEmpty(), key)
				Expect(route.Exposure).To(Equal(platformbootstrap.Internal), key)
			}
			if strings.HasPrefix(route.Pattern, "/integrations/restricted/connections") && !strings.HasSuffix(route.Pattern, "/callback") {
				Expect(route.Access).To(Equal(platformbootstrap.Restricted), key)
				Expect(route.Exposure).To(Equal(platformbootstrap.Internal), key)
				Expect(route.Policy.RequireActor).To(BeTrue(), key)
				Expect(route.Policy.RequireWorkload).To(BeTrue(), key)
				Expect(route.Policy.Capability).NotTo(BeEmpty(), key)
				Expect(route.Policy.TargetScope).To(Equal("TENANT"), key)
			}
		}
		Expect(want).To(BeEmpty(), "missing owner route descriptors")
	})

	It("uses the verified caller context and never trusts a forged tenant header", func() {
		controller := protectedconnections.New(service)
		requestBody := `{"provider":"GMAIL","ownerGid":"01a1b210-402c-7622-a33c-f82ceba26c7d"}`

		verified := httptest.NewRequest(
			http.MethodPost,
			"/integrations/restricted/connections",
			strings.NewReader(requestBody),
		)
		verified = verified.WithContext(clientprincipal.WithVerifiedPrincipal(
			verified.Context(),
			clientprincipal.VerifiedPrincipal{
				TenantID: "018f5d04-315c-75a9-b890-df0d02e787c1",
				ActorGID: "01a1b210-402c-7622-a33c-f82ceba26c7d",
			},
		))
		recorder := httptest.NewRecorder()
		controller.Create(recorder, verified)
		Expect(recorder.Code).To(Equal(http.StatusCreated))

		forged := httptest.NewRequest(
			http.MethodPost,
			"/integrations/restricted/connections",
			strings.NewReader(requestBody),
		)
		forged.Header.Set("X-Tenant-ID", "018f5d04-315c-75a9-b890-df0d02e787c1")
		forged.Header.Set("X-Forwarded-For", "127.0.0.1")
		recorder = httptest.NewRecorder()
		controller.Create(recorder, forged)
		Expect(recorder.Code).To(Equal(http.StatusForbidden))
	})

	It("adapts the verified Platform session principal for protected routes", func() {
		service := &sessionPrincipalService{}
		controller := protectedconnections.New(service)
		request := httptest.NewRequest(http.MethodGet, "/integrations/protected/connections", nil)
		request.Header.Set("X-Tenant-ID", "forged-tenant")
		request = request.WithContext(platformsession.WithPrincipal(request.Context(), platformsession.Principal{
			AccountID: "verified-account",
			SessionID: "verified-session",
			TenantID:  "verified-tenant",
			PersonGID: "verified-actor",
		}))
		recorder := httptest.NewRecorder()

		controller.List(recorder, request)

		Expect(recorder.Code).To(Equal(http.StatusOK))
		Expect(service.tenant).To(Equal("verified-tenant"))
		Expect(service.actor).To(Equal("verified-actor"))
	})
})
