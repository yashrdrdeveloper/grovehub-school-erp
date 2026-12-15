package impl_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"grovehub/libs/platform/session"
	providercontracts "grovehub/services/integration/internal/app/adapters/contracts"
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
	providerhelpers "grovehub/services/integration/internal/app/adapters/helpers"
	mailconstants "grovehub/services/integration/internal/app/adapters/mail/constants"
	maildto "grovehub/services/integration/internal/app/adapters/mail/dto"
	registryimpl "grovehub/services/integration/internal/app/adapters/operations/execute"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"grovehub/services/integration/internal/app/entity"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	actionimpl "grovehub/services/integration/internal/app/services/connection/operations/action/strategies/impl"
	oauth "grovehub/services/integration/internal/app/services/connection/operations/oauth"
	validatorimpl "grovehub/services/integration/internal/app/validators/connection/impl"
)

const (
	mailTestTenantID     = "123e4567-e89b-42d3-a456-426614174000"
	mailTestConnectionID = "018f47a0-7b2c-7abc-8def-123456789012"
	mailTestOwnerID      = "018f47a0-7b2c-7abc-8def-123456789013"
)

type mailActionRepository struct {
	connectionrepo.ConnectionRepository
}

func (mailActionRepository) Get(context.Context, string, string) (entity.Connection, error) {
	return entity.Connection{ID: mailTestConnectionID, TenantID: mailTestTenantID, OwnerGID: mailTestOwnerID, Provider: "GMAIL", Status: domainconstants.Active}, nil
}

type mailActionTokenProvider struct{}

func (mailActionTokenProvider) ValidProviderToken(context.Context, string, string) (maildto.OAuthToken, error) {
	return maildto.OAuthToken{AccessToken: "access"}, nil
}

type mailActionHandler func(context.Context, providerdto.Session, json.RawMessage) (any, error)

func (handler mailActionHandler) Execute(ctx context.Context, session providerdto.Session, input json.RawMessage) (any, error) {
	return handler(ctx, session, input)
}

var _ providercontracts.ActionHandler = mailActionHandler(nil)
var _ oauth.TokenProvider = mailActionTokenProvider{}

func TestMailSendBusinessValidationRunsBeforeAdapterDispatch(t *testing.T) {
	actions := registryimpl.NewActionRegistry()
	called := false
	if err := actions.Register("GMAIL", mailconstants.MailSend, mailActionHandler(func(context.Context, providerdto.Session, json.RawMessage) (any, error) {
		called = true
		return nil, nil
	})); err != nil {
		t.Fatal(err)
	}
	service := actionimpl.New(nil, nil, mailActionRepository{}, mailSenderFixture{}, actions, mailActionTokenProvider{}, validatorimpl.NewConnectionValidator())
	tenantID := mailTestTenantID
	connectionID := mailTestConnectionID
	ownerID := mailTestOwnerID
	ctx := session.WithTenantCheck(context.Background(), func(context.Context, string) (int64, error) { return 1, nil })
	ctx = session.WithPrincipal(ctx, session.Principal{TenantID: tenantID, PersonGID: ownerID, Admin: true, SessionGeneration: 1})

	for name, input := range map[string]string{
		"recipient":     `{"to":["bad address"],"subject":"Hello","body":{"text":"message"}}`,
		"subject":       `{"to":["recipient@example.test"],"subject":"Hello\nBcc:bad@example.test","body":{"text":"message"}}`,
		"attachment":    `{"to":["recipient@example.test"],"subject":"Hello","body":{"text":"message"},"attachments":[{"filename":"a.txt","contentType":"text/plain","contentBase64":"invalid!"}]}`,
		"body":          `{"to":["recipient@example.test"],"subject":"Hello","body":{}}`,
		"unknown field": `{"to":["recipient@example.test"],"subject":"Hello","body":{"text":"message"},"unknown":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			for _, system := range []bool{false, true} {
				var err error
				if system {
					_, err = service.ExecuteSystemMail(ctx, tenantID, json.RawMessage(input))
				} else {
					_, err = service.ExecuteAction(ctx, tenantID, connectionID, mailconstants.MailSend, json.RawMessage(input))
				}
				if err == nil {
					t.Fatalf("invalid mail accepted (system=%t)", system)
				}
				if !system && !errors.Is(err, providerhelpers.ErrInvalidActionInput) {
					t.Fatalf("unexpected error: %v", err)
				}
				if called {
					t.Fatal("invalid mail reached the external adapter")
				}
			}
		})
	}
}

type mailSenderFixture struct{}

func (mailSenderFixture) Get(context.Context, string) (entity.SystemMailSender, error) {
	return entity.SystemMailSender{ConnectionID: mailTestConnectionID}, nil
}
func (mailSenderFixture) Set(context.Context, entity.SystemMailSender) error { return nil }
