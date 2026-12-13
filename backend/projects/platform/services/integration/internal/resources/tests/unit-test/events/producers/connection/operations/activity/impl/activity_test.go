package impl_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/platform/scope"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	"grovehub/services/integration/internal/app/entity"
	activityimpl "grovehub/services/integration/internal/app/events/producers/connection/operations/activity/impl"
)

type eventStore struct{ events []infrastructure.Event }

func (store *eventStore) Enqueue(_ context.Context, event infrastructure.Event) error {
	store.events = append(store.events, event)
	return nil
}

func TestRecordActivityRequiresTransactionAndWritesVerifiedScope(t *testing.T) {
	store := &eventStore{}
	operation := activityimpl.New(store)
	entry := entity.Connection{ID: "22222222-2222-4222-8222-222222222222", TenantID: "33333333-3333-4333-8333-333333333333", OwnerGID: "44444444-4444-4444-8444-444444444444"}
	at := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	ctx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, ProjectID: "11111111-1111-4111-8111-111111111111", TenantID: entry.TenantID},
		Capability: "integration.connection.test", PrincipalType: scope.System, PrincipalID: "gmail-push",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := operation.Record(ctx, entry, "TESTED", at); err == nil {
		t.Fatal("activity event was recorded outside a transaction")
	}

	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	unit := coredatabase.NewUnitOfWork(db)
	if err := unit.Run(ctx, func(tx context.Context) error { return operation.Record(tx, entry, "TESTED", at) }); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if len(store.events) != 1 {
		t.Fatalf("outbox records = %d, want 1", len(store.events))
	}
	var envelope coreevents.Envelope[coreevents.AuditActivity]
	if err := json.Unmarshal(store.events[0].Payload, &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.ProjectID != "11111111-1111-4111-8111-111111111111" || envelope.Data.TenantID != entry.TenantID || envelope.Data.ActorID != "" || envelope.Data.AssetID != entry.ID || envelope.Data.Operation != "TESTED" {
		t.Fatalf("unexpected activity envelope: %+v", envelope)
	}
}
