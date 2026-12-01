package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	coresearch "grovehub/libs/core/search"
	client "grovehub/services/audit/client/producer"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"grovehub/libs/platform/scope"
	schoolgateway "grovehub/libs/platform/session"
	"grovehub/services/audit"
	dto "grovehub/services/audit/internal/app/dto/activity"
	consumer "grovehub/services/audit/internal/app/events/consumers/activity"
	"grovehub/services/audit/internal/app/events/consumers/activity/helpers"
	"grovehub/services/audit/internal/app/repository/activity"
	repo "grovehub/services/audit/internal/app/repository/activity/impl"
	rejection "grovehub/services/audit/internal/app/repository/rejection/impl"
	service "grovehub/services/audit/internal/app/services/activity/impl"
	"grovehub/services/infrastructure"
	"grovehub/services/infrastructure/client/messaging"
)

type access struct {
	deny       bool
	tenantDeny bool
}

func (auth access) AuthorizeProtectedRoute(ctx context.Context, pattern string) error {
	if auth.deny || (pattern != "POST /audit/protected/search" && pattern != "AUDIT tenant search") || (auth.tenantDeny && pattern == "AUDIT tenant search") {
		return errors.New("denied")
	}
	return nil
}

func TestAuditProjectionAndPersistence(t *testing.T) {
	dsn := os.Getenv("AUDIT_TEST_DSN")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := context.Background()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	var database string
	if err := db.Raw("SELECT current_database()").Scan(&database).Error; err != nil || database != "groovehub_rbac_test" {
		t.Fatal("disposable database required")
	}
	if err := audit.Bootstrap().Migration().Run(ctx, db); err != nil {
		t.Fatal(err)
	}
	tenant, account, actor := uuid.NewString(), uuid.NewString(), uuid.NewString()
	projectID := uuid.NewString()
	eventType := "identity.account.metadata.changed.v1"
	raw := func(eventID string, tenantID string, name string, version int) []byte {
		value, _ := json.Marshal(map[string]any{"projectId": projectID, "eventId": eventID, "eventType": eventType, "version": 1, "aggregateId": account, "occurredAt": time.Now().UTC(), "data": map[string]any{"tenantId": tenantID, "source": "identity", "assetType": "ACCOUNT", "actorId": actor, "subjectAccountId": account, "operation": "UPDATED", "assetVersion": version, "data": map[string]any{"new": map[string]any{"accountId": account, "username": name, "version": version}}}})
		return value
	}
	repository := repo.New(db)
	first, err := helpers.Project(ctx, eventType, raw(uuid.NewString(), tenant, "name", 2))
	if err != nil {
		t.Fatal(err)
	}
	duplicate, err := helpers.Project(ctx, eventType, raw(uuid.NewString(), tenant, "name", 2))
	if err != nil || first.AuditID != duplicate.AuditID {
		t.Fatal("logical replay generated different ID")
	}
	if err := repository.Insert(ctx, first); err != nil {
		t.Fatal(err)
	}
	if err := repository.Insert(ctx, duplicate); err != nil {
		t.Fatal(err)
	}
	reused, _ := helpers.Project(ctx, eventType, raw(duplicate.SourceEventID, tenant, "other revision", 99))
	if err := repository.Insert(ctx, reused); !errors.Is(err, activity.ErrConflict) {
		t.Fatalf("alias reuse accepted: %v", err)
	}
	var aliasCount int64
	if err := db.Raw("SELECT count(*) FROM audit.activities WHERE audit_id = ?", reused.AuditID).Scan(&aliasCount).Error; err != nil || aliasCount != 0 {
		t.Fatal("conflicting alias insert did not roll back")
	}
	conflict, _ := helpers.Project(ctx, eventType, raw(uuid.NewString(), tenant, "changed", 2))
	if err := repository.Insert(ctx, conflict); !errors.Is(err, activity.ErrConflict) {
		t.Fatalf("expected collision: %v", err)
	}
	foreign, _ := helpers.Project(ctx, eventType, raw(uuid.NewString(), uuid.NewString(), "name", 2))
	if err := repository.Insert(ctx, foreign); err != nil {
		t.Fatal(err)
	}
	second, _ := helpers.Project(ctx, eventType, raw(uuid.NewString(), tenant, "new", 3))
	if err := repository.Insert(ctx, second); err != nil {
		t.Fatal(err)
	}
	if _, err := helpers.Project(ctx, eventType, raw(uuid.NewString(), "", "name", 2)); err == nil {
		t.Fatal("unscoped event accepted")
	}
	// Reuse an envelope ID and tenant in a different project. Both
	// the deterministic activity ID and source receipt must remain isolated.
	otherProject := uuid.NewString()
	var foreignEnvelope map[string]any
	if err := json.Unmarshal(raw(first.SourceEventID, tenant, "name", 2), &foreignEnvelope); err != nil {
		t.Fatal(err)
	}
	foreignEnvelope["projectId"] = otherProject
	foreignRaw, _ := json.Marshal(foreignEnvelope)
	foreignProjectEntry, err := helpers.Project(ctx, eventType, foreignRaw)
	if err != nil || foreignProjectEntry.AuditID == first.AuditID {
		t.Fatal("project identity collision", err)
	}
	if err := repository.Insert(ctx, foreignProjectEntry); err != nil {
		t.Fatal("foreign project insert", err)
	}
	authCtx := schoolgateway.WithPrincipal(ctx, schoolgateway.Principal{ProjectID: projectID, TenantID: tenant, AccountID: account, SessionID: "verified"})
	reader := service.New(repository, access{tenantDeny: true})
	page, err := reader.Search(authCtx, dto.Search{Scope: "ME", Request: coresearch.Request{PageInfo: coresearch.PageRequest{PageNumber: 1, RowSize: 1}}})
	if err != nil || len(page.Items) != 1 || page.PageInfo.NextCursor == "" {
		t.Fatalf("first page failed: %v", err)
	}
	next, err := reader.Search(authCtx, dto.Search{Scope: "ME", Request: coresearch.Request{PageInfo: coresearch.PageRequest{PageNumber: 2, RowSize: 1, Cursor: page.PageInfo.NextCursor}}})
	if err != nil || len(next.Items) != 1 || next.Items[0].AuditID != first.AuditID || next.PageInfo.NextCursor != "" {
		t.Fatalf("next page failed: %v", err)
	}
	if string(next.Items[0].Data) == "" || string(next.Items[0].Data) == "null" {
		t.Fatal("missing projection")
	}
	if page.PageInfo.TotalRecords == nil || *page.PageInfo.TotalRecords != 2 {
		t.Fatal("scope count incorrect")
	}
	if _, err := reader.Search(authCtx, dto.Search{}); err == nil {
		t.Fatal("self-only principal can search tenant")
	}
	admin := service.New(repository, access{})
	filtered, err := admin.Search(authCtx, dto.Search{Request: coresearch.Request{SearchText: "UPDATED", Filters: []coresearch.Filter{{Field: "assetId", Operator: coresearch.OperatorEquals, Values: []string{account}}}, Sort: []coresearch.Sort{{Field: "operation", Direction: coresearch.DirectionAscending}, {Field: "occurredAt", Direction: coresearch.DirectionAscending}}, PageInfo: coresearch.PageRequest{PageNumber: 1, RowSize: 1}}})
	if err != nil || len(filtered.Items) != 1 || filtered.Items[0].AuditID != first.AuditID || filtered.PageInfo.NextCursor == "" {
		t.Fatalf("filtered sort failed: %v", err)
	}
	if _, err := admin.Search(authCtx, dto.Search{Request: coresearch.Request{Filters: []coresearch.Filter{{Field: "tenantId", Operator: coresearch.OperatorEquals, Values: []string{tenant}}}}}); err == nil {
		t.Fatal("tenant override accepted")
	}
	other := schoolgateway.WithPrincipal(ctx, schoolgateway.Principal{ProjectID: projectID, TenantID: tenant, AccountID: actor, SessionID: "verified"})
	empty, err := reader.Search(other, dto.Search{Scope: "ME"})
	if err != nil || len(empty.Items) != 0 {
		t.Fatal("actor-only access exposed another account")
	}
	var leaked bool
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM audit.activities WHERE data::text LIKE '%never-store%')").Scan(&leaked).Error; err != nil || leaked {
		t.Fatal("secret leaked into audit")
	}
	if _, err := service.New(repository, access{deny: true}).Search(authCtx, dto.Search{}); err == nil {
		t.Fatal("unauthorized search")
	}
	if err := db.Exec("DELETE FROM audit.activities WHERE audit_id = ?", first.AuditID).Error; err == nil {
		t.Fatal("audit was mutable")
	}
	handler := consumer.New(repository, rejection.New(db))
	malformed := messaging.Message{Payload: []byte("never-store invalid data")}
	for range 2 {
		if err := handler.Handle(ctx, eventType, malformed); err != nil {
			t.Fatal(err)
		}
	}
	conflictID := uuid.NewString()
	delivery := func(id, kind string) map[string]string {
		return map[string]string{"scope-level": "TENANT", "project-id": projectID, "tenant-id": tenant, "event-id": id, "event-type": kind, "source": "identity", "producer-source": "identity"}
	}
	if err := handler.Handle(ctx, eventType, messaging.Message{Payload: raw(conflictID, tenant, "changed", 2), Metadata: delivery(conflictID, eventType)}); err != nil {
		t.Fatal(err)
	}
	var rejected int64
	if err := db.Raw("SELECT count(*) FROM audit.rejected_events").Scan(&rejected).Error; err != nil || rejected != 2 {
		t.Fatalf("invalid rejection count %d: %v", rejected, err)
	}
	if err := db.Exec("TRUNCATE audit.rejected_events").Error; err == nil {
		t.Fatal("rejection evidence was mutable")
	}
	now := time.Now().UTC()
	occurrence := uuid.NewString()
	failed := client.Activity{OccurrenceID: occurrence, TenantID: tenant, Source: "identity", AssetType: "ACCOUNT", AssetID: account, SubjectAccountID: account, Operation: "LOGIN_FAILED", OccurredAt: now}
	envelope := func(value client.Activity) []byte {
		raw, err := json.Marshal(map[string]any{"projectId": projectID, "eventId": value.OccurrenceID, "eventType": client.ActivityOccurred, "version": 1, "aggregateId": value.AssetID, "occurredAt": value.OccurredAt, "data": value})
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	entry, err := helpers.Project(ctx, client.ActivityOccurred, envelope(failed))
	if err != nil || entry.ActorID != nil || entry.SubjectAccountID == nil || *entry.SubjectAccountID != account {
		t.Fatalf("failed login projection: %v", err)
	}
	for range 2 {
		if err := handler.Handle(ctx, client.ActivityOccurred, messaging.Message{Payload: envelope(failed), Metadata: delivery(failed.OccurrenceID, client.ActivityOccurred)}); err != nil {
			t.Fatal(err)
		}
	}
	failed.ActorID = "invalid-uuid"
	if _, err := helpers.Project(ctx, client.ActivityOccurred, envelope(failed)); err == nil {
		t.Fatal("malformed actor accepted")
	}
	self, err := reader.Search(authCtx, dto.Search{Scope: "ME", Request: coresearch.Request{Filters: []coresearch.Filter{{Field: "operation", Operator: coresearch.OperatorEquals, Values: []string{"LOGIN_FAILED"}}}}})
	if err != nil || len(self.Items) != 1 || self.Items[0].AuditID != entry.AuditID {
		t.Fatalf("failed login self visibility: %v", err)
	}
	// A forged but otherwise valid payload must not create an audit row.
	forgedID := uuid.NewString()
	forgedPayload := raw(forgedID, tenant, "forged", 88)
	forgedEntry, err := helpers.Project(ctx, eventType, forgedPayload)
	if err != nil {
		t.Fatal(err)
	}
	for _, metadata := range []map[string]string{
		nil,
		{"scope-level": "TENANT", "project-id": uuid.NewString(), "tenant-id": tenant, "event-id": forgedID},
		{"scope-level": "TENANT", "project-id": projectID, "tenant-id": uuid.NewString(), "event-id": forgedID},
		{"scope-level": "TENANT", "project-id": projectID, "tenant-id": tenant, "event-id": uuid.NewString()},
		{"scope-level": "PROJECT", "project-id": projectID, "tenant-id": tenant, "event-id": forgedID},
	} {
		outcome, err := handler.Process(ctx, eventType, messaging.Message{Payload: forgedPayload, Metadata: metadata})
		if err != nil || outcome != "invalid_event" {
			t.Fatal("forged broker ownership accepted", outcome, err)
		}
	}
	var forgedCount int64
	if err := db.Raw("SELECT count(*) FROM audit.activities WHERE audit_id=?", forgedEntry.AuditID).Scan(&forgedCount).Error; err != nil || forgedCount != 0 {
		t.Fatal("forged activity persisted", forgedCount, err)
	}
	replayEvent := uuid.NewString()
	replayPayload := raw(replayEvent, tenant, "replay", 4)
	publishCtx, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenant},
		Capability: "audit.record", PrincipalType: scope.System, PrincipalID: "audit-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	store := messaging.BindEventSource(infrastructure.NewEventStore(db), "identity")
	event := messaging.Event{EventID: replayEvent, Topic: client.ActivityTopic, Payload: replayPayload, Metadata: map[string]string{"project-id": projectID, "tenant-id": tenant, "source": "identity", "event-type": eventType}}
	if err := store.Enqueue(ctx, event); !errors.Is(err, scope.ErrDenied) {
		t.Fatalf("unverified ownership accepted: %v", err)
	}
	if err := store.Enqueue(publishCtx, event); err != nil {
		t.Fatal(err)
	}
	// The same event ID in another scope must not conflict or become SENT
	// when this project's copy is completed.
	duplicateProject := uuid.NewString()
	otherCtx, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: scope.Target{Level: scope.Tenant, ProjectID: duplicateProject, TenantID: tenant},
		Capability: "audit.record", PrincipalType: scope.System, PrincipalID: "audit-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	otherEvent := event
	var otherPayload map[string]any
	if err := json.Unmarshal(event.Payload, &otherPayload); err != nil {
		t.Fatal(err)
	}
	otherPayload["projectId"] = duplicateProject
	otherEvent.Payload, err = json.Marshal(otherPayload)
	if err != nil {
		t.Fatal(err)
	}
	otherEvent.Metadata = map[string]string{"project-id": duplicateProject, "tenant-id": tenant, "source": "identity", "event-type": eventType}
	if err := store.Enqueue(otherCtx, otherEvent); err != nil {
		t.Fatal("same ID in another project conflicts", err)
	}
	source := infrastructure.NewReplaySource(db)
	request := audit.ReplayRequest{ProjectID: projectID, TenantID: tenant, EventID: replayEvent}
	if _, err := audit.Replay(ctx, db, source, request); err == nil {
		t.Fatal("unpublished replay accepted")
	}
	if err := db.Exec("UPDATE infrastructure.messaging SET status = 'SENT',published_at=now() WHERE scope_level = 'TENANT' AND project_id = ? AND tenant_id = ? AND event_id = ?", projectID, tenant, replayEvent).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := source.Published(ctx, duplicateProject, tenant, replayEvent); err == nil {
		t.Fatal("other scoped event was incorrectly marked sent")
	}
	if _, err := source.Published(ctx, uuid.NewString(), tenant, replayEvent); err == nil {
		t.Fatal("replay source exposed another project")
	}
	if _, err := source.Published(ctx, projectID, uuid.NewString(), replayEvent); err == nil {
		t.Fatal("replay source exposed another tenant")
	}
	if _, err := source.Published(ctx, "", tenant, replayEvent); err == nil {
		t.Fatal("replay source accepted missing project")
	}
	if _, err := source.Published(ctx, projectID, tenant, replayEvent); err != nil {
		t.Fatal("replay source rejected matching ownership", err)
	}
	preview, err := audit.Replay(ctx, db, source, request)
	if err != nil || preview.Applied || preview.AuditID == "" {
		t.Fatalf("replay preview: %v", err)
	}
	var count int64
	if err := db.Raw("SELECT count(*) FROM audit.activities WHERE audit_id = ?", preview.AuditID).Scan(&count).Error; err != nil || count != 0 {
		t.Fatal("preview mutated data")
	}
	request.Apply = true
	request.OperatorLabel = "integration-test"
	wrong := request
	wrong.ProjectID = uuid.NewString()
	if _, err := audit.Replay(ctx, db, source, wrong); err == nil {
		t.Fatal("cross-project replay accepted")
	}
	wrong = request
	wrong.TenantID = uuid.NewString()
	if _, err := audit.Replay(ctx, db, source, wrong); err == nil {
		t.Fatal("cross-tenant replay accepted")
	}
	for range 2 {
		applied, err := audit.Replay(ctx, db, source, request)
		if err != nil || !applied.Applied || applied.AuditID != preview.AuditID || applied.ReplayID == "" {
			t.Fatalf("replay apply: %v", err)
		}
	}
	if err := db.Raw("SELECT count(*) FROM audit.activities WHERE audit_id = ?", preview.AuditID).Scan(&count).Error; err != nil || count != 1 {
		t.Fatal("replay duplicated activity")
	}
	if err := db.Raw("SELECT count(*) FROM audit.replay_runs WHERE source_event_id = ?", replayEvent).Scan(&count).Error; err != nil || count != 2 {
		t.Fatal("missing replay receipts")
	}
	if err := db.Exec("DELETE FROM audit.replay_runs WHERE source_event_id = ?", replayEvent).Error; err == nil {
		t.Fatal("mutable replay evidence")
	}
}
