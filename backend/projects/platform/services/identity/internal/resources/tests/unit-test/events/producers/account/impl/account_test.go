package impl_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/platform/scope"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/account/impl"
	changedimpl "grovehub/services/identity/internal/app/events/producers/account/operations/changed/impl"
	mapperimpl "grovehub/services/identity/internal/app/mappers/account/impl"
	"grovehub/services/infrastructure/client/messaging"
)

type store struct {
	events []messaging.Event
}

func (s *store) Enqueue(_ context.Context, event messaging.Event) error {
	s.events = append(s.events, event)
	return nil
}

func TestScopedAccountEvents(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	tenant, other := "tenant-a", "tenant-b"
	outbox := &store{}
	p := impl.New(changedimpl.New(outbox, mapperimpl.New()))
	ctx := context.Background()
	account := &entity.Account{AccountID: "account", TenantID: &tenant}
	foreign := &entity.Account{AccountID: "account", TenantID: &other}
	global := &entity.Account{AccountID: "account"}
	bind := func(target scope.Target) context.Context {
		verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{
			Target: target, Capability: "identity.account.test", PrincipalType: scope.System, PrincipalID: "test",
		})
		if err != nil {
			t.Fatal(err)
		}
		return verified
	}
	tenantCtx := bind(scope.Target{Level: scope.Tenant, ProjectID: project, TenantID: tenant})
	platformCtx := bind(scope.Target{Level: scope.Platform})
	raw, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: raw}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	unit := coredatabase.NewUnitOfWork(db)
	projectCtx := bind(scope.Target{Level: scope.Project, ProjectID: project})
	for _, tc := range []struct {
		ctx       context.Context
		old, next *entity.Account
	}{
		{ctx, nil, account},
		{tenantCtx, foreign, account},
		{tenantCtx, nil, global},
		{platformCtx, nil, account},
		{projectCtx, nil, global},
		{tenantCtx, nil, nil},
	} {
		if err := p.Enqueue(tc.ctx, "UPDATED", tc.old, tc.next); !errors.Is(err, scope.ErrDenied) {
			t.Fatalf("invalid owner accepted: %v", err)
		}
	}
	if len(outbox.events) != 0 {
		t.Fatal("invalid events persisted")
	}
	if err := p.Enqueue(tenantCtx, "CREATED", nil, account); !errors.Is(err, errorconstants.ErrAccountEventTransactionRequired) {
		t.Fatalf("account event was allowed outside its business transaction: %v", err)
	}
	correlated := coreevents.WithCausationID(coreevents.WithCorrelationID(tenantCtx, "request-1"), "command-1")
	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()
	if err := unit.Run(correlated, func(tx context.Context) error { return p.Enqueue(tx, "CREATED", nil, account) }); err != nil {
		t.Fatal(err)
	}
	// GORM begins before invoking the callback, so expectations are asserted at
	// the end after both event-producing transactions have completed.
	event := outbox.events[0]
	var envelope struct {
		ProjectID     string `json:"projectId"`
		CorrelationID string `json:"correlationId"`
		CausationID   string `json:"causationId"`
	}
	if err := json.Unmarshal(event.Payload, &envelope); err != nil || envelope.ProjectID != project || envelope.CorrelationID != "request-1" || envelope.CausationID != "command-1" || event.Metadata["project-id"] != project || event.Metadata["tenant-id"] != tenant || event.Metadata[coreevents.CorrelationIDMetadata] != envelope.CorrelationID || event.Metadata[coreevents.CausationIDMetadata] != envelope.CausationID {
		t.Fatalf("incorrect event ownership: %v, %+v", err, event.Metadata)
	}
	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()
	if err := unit.Run(platformCtx, func(tx context.Context) error { return p.Enqueue(tx, "CREATED", nil, global) }); err != nil {
		t.Fatal(err)
	}
	if outbox.events[1].Metadata["scope-level"] != "PLATFORM" || outbox.events[1].Metadata["project-id"] != "" {
		t.Fatal("incorrect platform event ownership")
	}
	var uncorrelated struct {
		CorrelationID string `json:"correlationId"`
		CausationID   string `json:"causationId"`
	}
	if err := json.Unmarshal(outbox.events[1].Payload, &uncorrelated); err != nil || uncorrelated.CorrelationID != "" || uncorrelated.CausationID != "" || outbox.events[1].Metadata[coreevents.CorrelationIDMetadata] != "" || outbox.events[1].Metadata[coreevents.CausationIDMetadata] != "" {
		t.Fatalf("empty correlation identifiers were fabricated: envelope=%+v metadata=%+v err=%v", uncorrelated, outbox.events[1].Metadata, err)
	}
	if err := sqlMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
