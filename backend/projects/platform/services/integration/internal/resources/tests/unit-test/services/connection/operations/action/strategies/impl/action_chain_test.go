package impl_test

import (
	"context"
	"encoding/json"
	"errors"
	"grovehub/libs/platform/session"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"testing"

	"grovehub/services/integration/internal/app/entity"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	mailconstants "grovehub/services/integration/internal/app/providers/mailprovider/constants"
	repository "grovehub/services/integration/internal/app/repository/connection"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/action/strategies/impl"
)

func adminContext() context.Context {
	return session.WithPrincipal(context.Background(), session.Principal{TenantID: "tenant", PersonGID: "admin", Admin: true})
}

func TestActionOperationsRejectMissingRepositories(t *testing.T) {
	service := impl.New(nil, nil, nil, nil, nil, nil, nil)
	if _, err := service.ExecuteAction(context.Background(), "tenant", "connection", mailconstants.MailSend, json.RawMessage("{}")); !errors.Is(err, providerhelpers.ErrProviderUnavailable) {
		t.Fatalf("ExecuteAction error = %v, want provider unavailable", err)
	}
	if err := service.ConfigureSystemMailSender(adminContext(), "tenant", "connection"); !errors.Is(err, providerhelpers.ErrProviderUnavailable) {
		t.Fatalf("ConfigureSystemMailSender error = %v, want provider unavailable", err)
	}
}

type actionChainStore struct {
	repository.ConnectionRepository
	connection  entity.Connection
	err         error
	getCalls    int
	senderCalls int
}

type senderStore struct {
	err   error
	calls int
}

func (s *senderStore) Get(context.Context, string) (entity.SystemMailSender, error) {
	s.calls++
	return entity.SystemMailSender{}, s.err
}
func (*senderStore) Set(context.Context, entity.SystemMailSender) error { return nil }

func (s *actionChainStore) Get(_ context.Context, tenantID, connectionID string) (entity.Connection, error) {
	s.getCalls++
	if tenantID != "tenant" || connectionID != "connection" {
		return entity.Connection{}, errors.New("unexpected scope")
	}
	return s.connection, s.err
}

func (s *actionChainStore) SystemMailSender(_ context.Context, tenantID string) (entity.Connection, error) {
	s.senderCalls++
	return entity.Connection{}, s.err
}

func TestActionChainStopsBeforeAuthentication(t *testing.T) {
	injected := errors.New("repository failure")
	for _, tc := range []struct {
		name    string
		status  string
		repoErr error
		wantErr error
	}{
		{"repository failure", domainconstants.Active, injected, injected},
		{"inactive", domainconstants.Disconnected, nil, helpers.ErrConnectionInactive},
		{"missing provider registry", domainconstants.Active, nil, providerhelpers.ErrProviderUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &actionChainStore{connection: entity.Connection{ID: "connection", TenantID: "tenant", Status: tc.status}, err: tc.repoErr}
			senders := &senderStore{err: tc.repoErr}
			service := impl.New(nil, nil, store, senders, nil, nil, nil)
			result, err := service.ExecuteAction(context.Background(), "tenant", "connection", mailconstants.MailSend, json.RawMessage("{}"))
			if result != nil || !errors.Is(err, tc.wantErr) {
				t.Fatalf("unexpected action result: %v, %v", result, err)
			}
			if err := service.ConfigureSystemMailSender(adminContext(), "tenant", "connection"); !errors.Is(err, tc.wantErr) {
				t.Fatalf("unexpected configuration result: %v", err)
			}
			if store.getCalls != 2 {
				t.Fatalf("unexpected scoped lookups: %d", store.getCalls)
			}
		})
	}
}

func TestSystemMailChainRejectsInvalidDeliveryBeforeLookup(t *testing.T) {
	for _, input := range []string{
		"{",
		"{\"deliveryId\":123}",
		"{\"deliveryId\":\"invalid\"}",
		"{\"deliveryId\":\"00000000-0000-0000-0000-000000000000\"}",
		"{\"deliveryId\":\"123e4567-e89b-12d3-a456-426614174000\"}",
	} {
		t.Run(input, func(t *testing.T) {
			store := &actionChainStore{}
			result, err := impl.New(nil, nil, store, &senderStore{}, nil, nil, nil).ExecuteSystemMail(context.Background(), "tenant", json.RawMessage(input))
			if result != nil || err == nil || store.senderCalls != 0 || store.getCalls != 0 {
				t.Fatalf("invalid input reached sender lookup: %v, %v", result, err)
			}
		})
	}
}

func TestSystemMailChainPropagatesSenderLookupFailure(t *testing.T) {
	injected := errors.New("sender unavailable")
	store := &actionChainStore{}
	senders := &senderStore{err: injected}
	result, err := impl.New(nil, nil, store, senders, nil, nil, nil).ExecuteSystemMail(context.Background(), "tenant", json.RawMessage("{}"))
	if result != nil || !errors.Is(err, injected) || senders.calls != 1 || store.getCalls != 0 {
		t.Fatalf("unexpected mail result: %v, %v", result, err)
	}
}
