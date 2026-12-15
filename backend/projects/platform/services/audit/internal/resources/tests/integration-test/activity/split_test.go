package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	bootstrap "grovehub/launcher"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit"
	auditbootstrap "grovehub/services/audit/bootstrap"
	infrastructurebootstrap "grovehub/services/infrastructure/bootstrap"
	"grovehub/services/infrastructure/client/messaging"
)

func TestSeparateAuditDatabase(t *testing.T) {
	if os.Getenv("AUDIT_SPLIT_TEST_DSN") == "" || os.Getenv("AUDIT_TEST_DSN") == "" {
		t.Skip("requires two disposable PostgreSQL databases")
	}
	t.Setenv("DATABASE_URL", os.Getenv("AUDIT_TEST_DSN"))
	t.Setenv("AUDIT_DATABASE_URL", "")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	business, err := bootstrap.NewPostgresDB(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := business.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	checkDatabase(t, business, "groovehub_rbac_test")
	shared, release, err := bootstrap.NewAuditPostgresDB(ctx, business)
	if err != nil || shared != business {
		t.Fatalf("shared pool: %v", err)
	}
	release()
	if err := sqlDB.PingContext(ctx); err != nil {
		t.Fatal("borrowed pool closed")
	}
	t.Setenv("AUDIT_DATABASE_URL", os.Getenv("AUDIT_SPLIT_TEST_DSN"))
	target, closeTarget, err := bootstrap.NewAuditPostgresDB(ctx, business)
	if err != nil {
		t.Fatal(err)
	}
	defer closeTarget()
	checkDatabase(t, target, "groovehub_audit_test")
	if target == business {
		t.Fatal("Audit did not open independent pool")
	}
	if err := auditbootstrap.Operator().Migration().Run(ctx, target); err != nil {
		t.Fatal(err)
	}
	var hasOutbox bool
	if err := target.Raw("SELECT to_regclass('infrastructure.messaging') IS NOT NULL").Scan(&hasOutbox).Error; err != nil || hasOutbox {
		t.Fatal("Audit database must not contain business outbox")
	}
	tenant, account, event := uuid.NewString(), uuid.NewString(), uuid.NewString()
	projectID := uuid.NewString()
	ctx, err = scope.WithVerifiedExecution(ctx, scope.Execution{Target: scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenant}, PrincipalType: scope.Workload, PrincipalID: account, WorkloadID: account, Capability: "audit.event.write"})
	if err != nil {
		t.Fatal(err)
	}
	activity := coreevents.AuditActivity{OccurrenceID: event, TenantID: tenant, Source: "identity", AssetType: "ACCOUNT", AssetID: account, ActorID: account, Operation: "LOGIN_SUCCEEDED", OccurredAt: time.Now().UTC()}
	store := messaging.BindEventSource(infrastructurebootstrap.NewEventStore(business), "identity")
	enqueue := func(tx context.Context) error {
		envelope := coreevents.NewEnvelope(tx, coreevents.Metadata{
			ProjectID: projectID, EventID: event, EventType: coreevents.AuditActivityEventType,
			Version: 1, AggregateID: account, OccurredAt: activity.OccurredAt,
		}, activity)
		payload, err := json.Marshal(envelope)
		if err != nil {
			return err
		}
		return store.Enqueue(tx, messaging.Event{
			EventID: event, Topic: coreevents.AuditActivityTopic, Payload: payload,
			Metadata: map[string]string{
				coreevents.EventTypeMetadata: coreevents.AuditActivityEventType,
				coreevents.EventIDMetadata:   event, coreevents.ProjectIDMetadata: projectID,
				coreevents.TenantIDMetadata: tenant, coreevents.SourceMetadata: "identity",
			},
		})
	}
	rollback := errors.New("injected rollback")
	if err := coredatabase.RunTransaction(ctx, business, func(tx context.Context) error {
		if err := enqueue(tx); err != nil {
			return err
		}
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatalf("producer transaction rollback: %v", err)
	}
	var count int64
	if err := business.Raw("SELECT count(*) FROM infrastructure.messaging WHERE event_id = ?", event).Scan(&count).Error; err != nil || count != 0 {
		t.Fatal("rolled-back outbox persisted")
	}
	if err := coredatabase.RunTransaction(ctx, business, enqueue); err != nil {
		t.Fatal(err)
	}
	if err := business.Exec("UPDATE infrastructure.messaging SET status='SENT',published_at=now() WHERE event_id = ?", event).Error; err != nil {
		t.Fatal(err)
	}
	result, err := audit.Replay(ctx, target, infrastructurebootstrap.NewReplaySource(business), audit.ReplayRequest{ProjectID: projectID, TenantID: tenant, EventID: event, Apply: true, OperatorLabel: "split-test"})
	if err != nil || !result.Applied {
		t.Fatalf("split replay: %v", err)
	}
	if err := target.Raw("SELECT count(*) FROM audit.activities WHERE source_event_id = ?", event).Scan(&count).Error; err != nil || count != 1 {
		t.Fatal("missing target activity")
	}
	if err := business.Raw("SELECT count(*) FROM audit.activities WHERE source_event_id = ?", event).Scan(&count).Error; err != nil || count != 0 {
		t.Fatal("activity written to business database")
	}
}

func checkDatabase(t *testing.T, db *gorm.DB, expected string) {
	t.Helper()
	var name string
	if err := db.Raw("SELECT current_database()").Scan(&name).Error; err != nil || name != expected {
		t.Fatal("disposable database required")
	}
}
