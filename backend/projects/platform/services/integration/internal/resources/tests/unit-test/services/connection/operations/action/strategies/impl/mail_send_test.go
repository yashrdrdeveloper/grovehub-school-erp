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
	service := actionimpl.New(nil, nil, mailActionRepository{}, nil, actions, mailActionTokenProvider{}, validatorimpl.NewConnectionValidator())
	tenantID := mailTestTenantID
	connectionID := mailTestConnectionID
	ownerID := mailTestOwnerID
	ctx := session.WithTenantCheck(context.Background(), func(context.Context, string) (int64, error) { return 1, nil })
	ctx = session.WithPrincipal(ctx, session.Principal{TenantID: tenantID, PersonGID: ownerID, Admin: true, SessionGeneration: 1})

	input := json.RawMessage(`{"to":["bad address"],"subject":"Hello","body":{"text":"message"}}`)
	if _, err := service.ExecuteAction(ctx, tenantID, connectionID, mailconstants.MailSend, input); !errors.Is(err, providerhelpers.ErrInvalidActionInput) {
		t.Fatalf("mail send error = %v, want invalid action input", err)
	}
	if called {
		t.Fatal("invalid mail reached the external adapter")
	}
}
