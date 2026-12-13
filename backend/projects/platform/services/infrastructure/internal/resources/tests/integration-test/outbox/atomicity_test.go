package outbox_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/platform/scope"
	"grovehub/services/infrastructure/bootstrap"
	clientmessaging "grovehub/services/infrastructure/client/messaging"
	"grovehub/services/infrastructure/internal/app/dto/messaging"
	messagingmapper "grovehub/services/infrastructure/internal/app/mappers/messaging/impl"
	messagingrepo "grovehub/services/infrastructure/internal/app/repository/messaging/impl"
	eventstore "grovehub/services/infrastructure/internal/app/services/eventstore/impl"
	messagingvalidator "grovehub/services/infrastructure/internal/app/validators/messaging/impl"
)

func TestOutboxEnqueueSharesBusinessTransaction(t *testing.T) {
	dsn := os.Getenv("INFRASTRUCTURE_TEST_DSN")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := context.Background()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var database string
	if err := db.Raw("SELECT current_database()").Scan(&database).Error; err != nil || database != "groovehub_infrastructure_test" {
		t.Fatal("disposable database required")
	}
	if err := bootstrap.Operator().Migration().Run(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := eventstore.New(messagingrepo.New(db), messagingvalidator.New(), messagingmapper.New())
	uow := coredatabase.NewUnitOfWork(db)
	projectID, tenantID, workloadID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID},
		Capability: "test.outbox.write", PrincipalType: scope.Workload,
		PrincipalID: workloadID, WorkloadID: workloadID,
	})
	if err != nil {
		t.Fatal(err)
	}
	event := messaging.Event{EventID: uuid.NewString(), Topic: "test_atomicity", Payload: []byte(`{"ok":true}`)}
	rollback := errors.New("rollback business operation")
	if err := uow.Run(verified, func(tx context.Context) error {
		if err := store.Enqueue(tx, event); err != nil {
			return err
		}
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatalf("expected transaction rollback, got %v", err)
	}
	var count int64
	if err := db.Table("infrastructure.messaging").Where("event_id = ?", event.EventID).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("outbox row survived business rollback: count=%d err=%v", count, err)
	}
	if err := uow.Run(verified, func(tx context.Context) error { return store.Enqueue(tx, event) }); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("infrastructure.messaging").Where("event_id = ?", event.EventID).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("committed outbox row missing: count=%d err=%v", count, err)
	}

	// Match Integration's OAuth boundary: a project workload is narrowed only
	// after trusted state and the owned Connection resolve the tenant.
	callback, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: scope.Target{Level: scope.Project, ProjectID: projectID}, Capability: "integration.oauth.callback",
		CallerProjectID: projectID, PrincipalType: scope.Workload, PrincipalID: workloadID, WorkloadID: workloadID,
	})
	if err != nil {
		t.Fatal(err)
	}
	activityID := uuid.NewString()
	activityEvent := clientmessaging.Event{
		EventID: activityID, Topic: "audit_activity", Payload: []byte(`{"eventType":"audit.activity.occurred.v1"}`),
		Metadata: map[string]string{
			"event-id": activityID, "event-type": "audit.activity.occurred.v1",
			"project-id": projectID, "tenant-id": tenantID, "scope-level": "TENANT",
		},
	}
	if err := uow.Run(callback, func(tx context.Context) error { return store.Enqueue(tx, activityEvent) }); !errors.Is(err, scope.ErrDenied) {
		t.Fatalf("Infrastructure accepted tenant ownership under project scope: %v", err)
	}
	narrowed := scope.Execution{Target: scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID},
		Capability: "integration.oauth.callback", CallerProjectID: projectID,
		PrincipalType: scope.Workload, PrincipalID: workloadID, WorkloadID: workloadID}
	tenantExecution, err := scope.WithVerifiedExecution(ctx, narrowed)
	if err != nil {
		t.Fatal(err)
	}
	sourceBound := clientmessaging.BindEventSource(store, "integration")
	if err := uow.Run(tenantExecution, func(tx context.Context) error { return sourceBound.Enqueue(tx, activityEvent) }); err != nil {
		t.Fatalf("Infrastructure rejected trusted tenant-narrowed activity: %v", err)
	}
	var stored struct {
		ScopeLevel string          `gorm:"column:scope_level"`
		ProjectID  string          `gorm:"column:project_id"`
		TenantID   string          `gorm:"column:tenant_id"`
		Metadata   json.RawMessage `gorm:"column:metadata"`
	}
	if err := db.Table("infrastructure.messaging").Select("scope_level, project_id, tenant_id, metadata").Where("event_id = ?", activityID).Take(&stored).Error; err != nil {
		t.Fatal(err)
	}
	var storedMetadata map[string]string
	if err := json.Unmarshal(stored.Metadata, &storedMetadata); err != nil || stored.ScopeLevel != "TENANT" || stored.ProjectID != projectID || stored.TenantID != tenantID || storedMetadata["producer-source"] != "integration" {
		t.Fatalf("outbox metadata did not retain verified tenant/project/source ownership: row=%+v metadata=%+v err=%v", stored, storedMetadata, err)
	}
}
