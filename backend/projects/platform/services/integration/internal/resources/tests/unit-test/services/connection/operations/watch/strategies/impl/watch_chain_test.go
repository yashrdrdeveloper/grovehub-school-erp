package impl_test

import (
	"context"
	"errors"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"testing"
	"time"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	providers "grovehub/services/integration/internal/app/constants/provider"
	"grovehub/services/integration/internal/app/entity"
	"grovehub/services/integration/internal/app/externalService/mail/gmail"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	watchrepo "grovehub/services/integration/internal/app/repository/webhooksubscription"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/watch/strategies/impl"
)

type watchChainConnectionStore struct {
	connectionrepo.ConnectionRepository
	value entity.Connection
	err   error
	calls int
}

func (s *watchChainConnectionStore) Get(_ context.Context, tenantID, id string) (entity.Connection, error) {
	s.calls++
	if tenantID != "tenant" || id != "connection" {
		return entity.Connection{}, errors.New("unexpected scope")
	}
	return s.value, s.err
}

type watchChainStore struct {
	watchrepo.WatchRepository
	rows  []entity.Connection
	err   error
	calls int
}

func (s *watchChainStore) ExpiringWatches(_ context.Context, _ time.Time) ([]entity.Connection, error) {
	s.calls++
	return s.rows, s.err
}

func TestWatchChainAuthorizationAndConfiguration(t *testing.T) {
	ctx := context.Background()
	service := impl.New(nil, nil, nil, "", nil, nil, nil)
	if _, err := service.Watch(ctx, "tenant", "connection"); !errors.Is(err, helpers.ErrPushUnavailable) {
		t.Fatalf("unexpected watch error: %v", err)
	}
	if err := service.ProcessPush(ctx, gmail.PushNotification{}); !errors.Is(err, scope.ErrDenied) {
		t.Fatalf("unverified ingress accepted: %v", err)
	}
	if err := service.RenewExpiring(ctx); err != nil {
		t.Fatalf("disabled renewal failed: %v", err)
	}
}

func TestWatchAndRenewalRejectMissingRepositories(t *testing.T) {
	service := impl.New(nil, nil, &gmail.Client{}, "topic", nil, nil, nil)
	if _, err := service.Watch(context.Background(), "tenant", "connection"); !errors.Is(err, helpers.ErrPushUnavailable) {
		t.Fatalf("Watch error = %v, want push unavailable", err)
	}
	if err := service.RenewExpiring(context.Background()); !errors.Is(err, helpers.ErrPushUnavailable) {
		t.Fatalf("RenewExpiring error = %v, want push unavailable", err)
	}
}

func TestWatchChainRejectsInvalidConnections(t *testing.T) {
	injected := errors.New("repository failure")
	for _, tc := range []struct {
		name     string
		provider string
		status   string
		err      error
		want     error
	}{
		{"repository failure", providers.Gmail, domainconstants.Active, injected, injected},
		{"unsupported provider", providers.Outlook, domainconstants.Active, nil, helpers.ErrConnectionInactive},
		{"inactive connection", providers.Gmail, domainconstants.Disconnected, nil, helpers.ErrConnectionInactive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &watchChainConnectionStore{value: entity.Connection{Provider: tc.provider, Status: tc.status}, err: tc.err}
			service := impl.New(store, nil, &gmail.Client{}, "topic", nil, nil, nil)
			if _, err := service.Watch(context.Background(), "tenant", "connection"); !errors.Is(err, tc.want) || store.calls != 1 {
				t.Fatalf("unexpected watch outcome: %v, calls=%d", err, store.calls)
			}
		})
	}
}

func TestWatchRenewalSkipsInactiveTenant(t *testing.T) {
	store := &watchChainStore{rows: []entity.Connection{{ID: "connection", TenantID: "tenant"}}}
	ctx := helpers.WithTenantState(context.Background(), func(_ context.Context, _ string) (session.TenantState, error) {
		return session.TenantState{Generation: 2, Active: false}, nil
	})
	service := impl.New(nil, store, &gmail.Client{}, "topic", nil, nil, nil)
	if err := service.RenewExpiring(ctx); err != nil || store.calls != 1 {
		t.Fatalf("unexpected renewal result: %v, calls=%d", err, store.calls)
	}
}

func TestWatchRenewalPropagatesRepositoryError(t *testing.T) {
	injected := errors.New("watch repository failure")
	store := &watchChainStore{err: injected}
	service := impl.New(nil, store, &gmail.Client{}, "topic", nil, nil, nil)
	if err := service.RenewExpiring(context.Background()); !errors.Is(err, injected) {
		t.Fatalf("unexpected renewal error: %v", err)
	}
}
