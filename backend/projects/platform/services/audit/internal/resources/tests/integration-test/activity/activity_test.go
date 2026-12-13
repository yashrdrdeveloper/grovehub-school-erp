package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"

	coreevents "grovehub/libs/core/events"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/platform/scope"
	session "grovehub/libs/platform/session"
	"grovehub/services/audit"
	auditbootstrap "grovehub/services/audit/bootstrap"
	"grovehub/services/audit/internal/app/accessor/identity"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/entity"
	consumer "grovehub/services/audit/internal/app/events/consumers/activity/impl"
	processhelpers "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/helpers"
	processimpl "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/impl"
	processstrategy "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies/impl"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity/impl"
	"grovehub/services/audit/internal/app/repository/activity"
	repo "grovehub/services/audit/internal/app/repository/activity/impl"
	eventreceiptrepo "grovehub/services/audit/internal/app/repository/eventreceipt/impl"
	rejection "grovehub/services/audit/internal/app/repository/rejectedevent/impl"
	service "grovehub/services/audit/internal/app/services/activity/impl"
	activityvalidator "grovehub/services/audit/internal/app/validators/activity/impl"
	eventvalidator "grovehub/services/audit/internal/app/validators/events/impl"
	"grovehub/services/infrastructure"
	infrastructurebootstrap "grovehub/services/infrastructure/bootstrap"
	"grovehub/services/infrastructure/client/messaging"
)

type access struct {
	deny       bool
	tenantDeny bool
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func (auth access) Check(_ context.Context, request identity.CheckRequest) (identity.CheckResponse, error) {
	if auth.deny {
		return identity.CheckResponse{}, errors.New("denied")
	}
	if len(request.Permissions) != 1 {
		return identity.CheckResponse{}, errors.New("unexpected permission request")
	}
	return identity.CheckResponse{Permissions: []identity.Decision{{Code: request.Permissions[0], Allowed: !auth.tenantDeny}}}, nil
}

func (access) Register(context.Context, identity.Registration) (identity.RegistrationResult, error) {
	return identity.RegistrationResult{}, nil
}

func (access) AccessVerifier() session.AccessVerifier { return nil }

func projectActivity(ctx context.Context, eventType string, payload []byte) (entity.Activity, error) {
	return processhelpers.Project(ctx, eventType, payload, eventvalidator.New(), activitymapper.NewActivityMapper())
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
	if err := auditbootstrap.Operator().Migration().Run(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := infrastructurebootstrap.Operator().Migration().Run(ctx, db); err != nil {
		t.Fatal(err)
	}
	tenant, account, actor := uuid.NewString(), uuid.NewString(), uuid.NewString()
	projectID := uuid.NewString()
	eventType := coreevents.AuditActivityEventType
	occurredAt := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	rawWithTime := func(eventID string, tenantID string, name string, version int, eventTime time.Time) []byte {
		data := coreevents.AuditActivity{
			OccurrenceID: eventID, TenantID: tenantID, Source: "identity", AssetType: "ACCOUNT",
			AssetID: account, ActorID: actor, SubjectAccountID: account, Operation: "UPDATED",
			AssetVersion: int64(version), OccurredAt: eventTime,
			Data: json.RawMessage(fmt.Sprintf(`{"new":{"accountId":%q,"username":%q,"version":%d}}`, account, name, version)),
		}
		if version > 0 {
			data.OccurrenceID = coreevents.VersionedAuditEventID(projectID, data)
		}
		envelope := coreevents.Envelope[coreevents.AuditActivity]{
			ProjectID: projectID, EventID: data.OccurrenceID, EventType: eventType,
			Version: 1, AggregateID: account, OccurredAt: eventTime, Data: data,
		}
		value, _ := json.Marshal(envelope)
		return value
	}
	raw := func(eventID string, tenantID string, name string, version int) []byte {
		return rawWithTime(eventID, tenantID, name, version, occurredAt)
	}
	repository := repo.New(db)
	first, err := projectActivity(ctx, eventType, raw(uuid.NewString(), tenant, "name", 2))
	if err != nil {
		t.Fatal(err)
	}
	duplicate, err := projectActivity(ctx, eventType, raw(uuid.NewString(), tenant, "name", 2))
	if err != nil || first.AuditID != duplicate.AuditID {
		t.Fatal("logical replay generated different ID")
	}
	if err := repository.Insert(ctx, first); err != nil {
		t.Fatal(err)
	}
	if err := repository.Insert(ctx, duplicate); err != nil {
		t.Fatal(err)
	}
	changedTime, err := projectActivity(ctx, eventType, rawWithTime(uuid.NewString(), tenant, "name", 2, occurredAt.Add(time.Second)))
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Insert(ctx, changedTime); !errors.Is(err, activity.ErrConflict) {
		t.Fatalf("expected occurrence-time conflict: %v", err)
	}
	conflict, _ := projectActivity(ctx, eventType, raw(uuid.NewString(), tenant, "changed", 2))
	if err := repository.Insert(ctx, conflict); !errors.Is(err, activity.ErrConflict) {
		t.Fatalf("expected collision: %v", err)
	}
	foreign, _ := projectActivity(ctx, eventType, raw(uuid.NewString(), uuid.NewString(), "name", 2))
	if err := repository.Insert(ctx, foreign); err != nil {
		t.Fatal(err)
	}
	second, _ := projectActivity(ctx, eventType, rawWithTime(uuid.NewString(), tenant, "new", 3, occurredAt.Add(time.Minute)))
	if err := repository.Insert(ctx, second); err != nil {
		t.Fatal(err)
	}
	if _, err := projectActivity(ctx, eventType, raw(uuid.NewString(), "", "name", 2)); err == nil {
		t.Fatal("unscoped event accepted")
	}
	// Reuse an envelope ID and tenant in a different project. Both
	// the deterministic activity ID and source receipt must remain isolated.
	otherProject := uuid.NewString()
	foreignData := coreevents.AuditActivity{
		TenantID: tenant, Source: "identity", AssetType: "ACCOUNT", AssetID: account,
		ActorID: actor, SubjectAccountID: account, Operation: "UPDATED", AssetVersion: 2,
		OccurredAt: time.Now().UTC(), Data: json.RawMessage(`{"new":{"accountId":"other","username":"name","version":2}}`),
	}
	foreignData.OccurrenceID = coreevents.VersionedAuditEventID(otherProject, foreignData)
	foreignEnvelope := coreevents.Envelope[coreevents.AuditActivity]{
		ProjectID: otherProject, EventID: foreignData.OccurrenceID, EventType: eventType,
		Version: 1, AggregateID: account, OccurredAt: foreignData.OccurredAt, Data: foreignData,
	}
	foreignProjectEntry, err := projectActivity(ctx, eventType, mustJSON(t, foreignEnvelope))
	if err != nil || foreignProjectEntry.AuditID == first.AuditID {
		t.Fatal("project identity collision", err)
	}
	if err := repository.Insert(ctx, foreignProjectEntry); err != nil {
		t.Fatal("foreign project insert", err)
	}
	authCtx := session.WithPrincipal(ctx, session.Principal{ProjectID: projectID, TenantID: tenant, AccountID: account, SessionID: "verified"})
	reader := service.New(repository, access{tenantDeny: true}, activityvalidator.New(), activitymapper.NewActivityMapper())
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
	admin := service.New(repository, access{}, activityvalidator.New(), activitymapper.NewActivityMapper())
	filtered, err := admin.Search(authCtx, dto.Search{Request: coresearch.Request{SearchText: "UPDATED", Filters: []coresearch.Filter{{Field: "assetId", Operator: coresearch.OperatorEquals, Values: []string{account}}}, Sort: []coresearch.Sort{{Field: "operation", Direction: coresearch.DirectionAscending}, {Field: "occurredAt", Direction: coresearch.DirectionAscending}}, PageInfo: coresearch.PageRequest{PageNumber: 1, RowSize: 1}}})
	if err != nil || len(filtered.Items) != 1 || filtered.Items[0].AuditID != first.AuditID || filtered.PageInfo.NextCursor == "" {
		t.Fatalf("filtered sort failed: %v", err)
	}
	if _, err := admin.Search(authCtx, dto.Search{Request: coresearch.Request{Filters: []coresearch.Filter{{Field: "tenantId", Operator: coresearch.OperatorEquals, Values: []string{tenant}}}}}); err == nil {
		t.Fatal("tenant override accepted")
	}
	other := session.WithPrincipal(ctx, session.Principal{ProjectID: projectID, TenantID: tenant, AccountID: actor, SessionID: "verified"})
	empty, err := reader.Search(other, dto.Search{Scope: "ME"})
	if err != nil || len(empty.Items) != 0 {
		t.Fatal("actor-only access exposed another account")
	}
	var leaked bool
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM audit.activities WHERE data::text LIKE '%never-store%')").Scan(&leaked).Error; err != nil || leaked {
		t.Fatal("secret leaked into audit")
	}
	if _, err := service.New(repository, access{deny: true}, activityvalidator.New(), activitymapper.NewActivityMapper()).Search(authCtx, dto.Search{}); err == nil {
		t.Fatal("unauthorized search")
	}
	if err := db.Exec("DELETE FROM audit.activities WHERE audit_id = ?", first.AuditID).Error; err == nil {
		t.Fatal("audit was mutable")
	}
	validator := eventvalidator.New()
	handler := consumer.New(processimpl.New(processstrategy.New(coredatabase.NewUnitOfWork(db), repository, eventreceiptrepo.New(db), rejection.New(db), validator, activitymapper.NewActivityMapper())))
	malformed := messaging.Message{Payload: []byte("never-store invalid data")}
	for range 2 {
		if _, err := handler.Process(ctx, eventType, malformed); err != nil {
			t.Fatal(err)
		}
	}
	conflictID := uuid.NewString()
	delivery := func(id, kind string) map[string]string {
		return map[string]string{"scope-level": "TENANT", "project-id": projectID, "tenant-id": tenant, "event-id": id, "event-type": kind, "source": "identity", "producer-source": "identity"}
	}
	if _, err := handler.Process(ctx, eventType, messaging.Message{Payload: raw(conflictID, tenant, "changed", 2), Metadata: delivery(conflictID, eventType)}); err != nil {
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
	failed := coreevents.AuditActivity{OccurrenceID: occurrence, TenantID: tenant, Source: "identity", AssetType: "ACCOUNT", AssetID: account, SubjectAccountID: account, Operation: "LOGIN_FAILED", OccurredAt: now}
	envelope := func(value coreevents.AuditActivity) []byte {
		raw, err := json.Marshal(coreevents.Envelope[coreevents.AuditActivity]{
			ProjectID: projectID, EventID: value.OccurrenceID, EventType: coreevents.AuditActivityEventType,
			Version: 1, AggregateID: value.AssetID, OccurredAt: value.OccurredAt, Data: value,
		})
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	entry, err := projectActivity(ctx, coreevents.AuditActivityEventType, envelope(failed))
	if err != nil || entry.ActorID != nil || entry.SubjectAccountID == nil || *entry.SubjectAccountID != account {
		t.Fatalf("failed login projection: %v", err)
	}
	for range 2 {
		if _, err := handler.Process(ctx, coreevents.AuditActivityEventType, messaging.Message{Payload: envelope(failed), Metadata: delivery(failed.OccurrenceID, coreevents.AuditActivityEventType)}); err != nil {
			t.Fatal(err)
		}
	}
	failed.ActorID = "invalid-uuid"
	if _, err := projectActivity(ctx, coreevents.AuditActivityEventType, envelope(failed)); err == nil {
		t.Fatal("malformed actor accepted")
	}
	self, err := reader.Search(authCtx, dto.Search{Scope: "ME", Request: coresearch.Request{Filters: []coresearch.Filter{{Field: "operation", Operator: coresearch.OperatorEquals, Values: []string{"LOGIN_FAILED"}}}}})
	if err != nil || len(self.Items) != 1 || self.Items[0].AuditID != entry.AuditID {
		t.Fatalf("failed login self visibility: %v", err)
	}
	// A forged but otherwise valid payload must not create an audit row.
	forgedID := uuid.NewString()
	forgedPayload := raw(forgedID, tenant, "forged", 88)
	forgedEntry, err := projectActivity(ctx, eventType, forgedPayload)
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
	replayActivity := coreevents.AuditActivity{TenantID: tenant, Source: "identity", AssetType: "ACCOUNT", AssetID: account, Operation: "UPDATED", AssetVersion: 4, OccurredAt: time.Now().UTC()}
	replayEvent := coreevents.VersionedAuditEventID(projectID, replayActivity)
	replayPayload := raw(replayEvent, tenant, "replay", 4)
	publishCtx, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenant},
		Capability: "audit.record", PrincipalType: scope.System, PrincipalID: "audit-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	store := messaging.BindEventSource(infrastructure.NewEventStore(db), "identity")
	event := messaging.Event{EventID: replayEvent, Topic: coreevents.AuditActivityTopic, Payload: replayPayload, Metadata: map[string]string{"project-id": projectID, "tenant-id": tenant, "source": "identity", "event-type": eventType}}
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
		Target:     scope.Target{Level: scope.Tenant, ProjectID: duplicateProject, TenantID: tenant},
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
