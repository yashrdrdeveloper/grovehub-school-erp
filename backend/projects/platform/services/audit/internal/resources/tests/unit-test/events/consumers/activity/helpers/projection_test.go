package helpers_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	coreevents "grovehub/libs/core/events"
	processhelpers "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/helpers"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity/impl"
	eventvalidator "grovehub/services/audit/internal/app/validators/events/impl"
)

const projectID = "11111111-1111-4111-8111-111111111111"
const assetID = "22222222-2222-4222-8222-222222222222"
const eventID = "33333333-3333-4333-8333-333333333333"

func marshalEvent(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestGenericVersionedActivityDeduplicates(t *testing.T) {
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	data := coreevents.AuditActivity{
		TenantID: "tenant", Source: "identity", AssetType: "ACCOUNT", AssetID: assetID,
		Operation: "UPDATED", AssetVersion: 2, ActorID: assetID,
		OccurredAt: now, Data: json.RawMessage(`{"new":{"version":2},"old":{"version":1}}`),
	}
	data.OccurrenceID = coreevents.VersionedAuditEventID(projectID, data)
	event := coreevents.Envelope[coreevents.AuditActivity]{
		ProjectID: projectID, EventID: data.OccurrenceID, EventType: coreevents.AuditActivityEventType,
		Version: 1, AggregateID: assetID, OccurredAt: now, Data: data,
	}
	first, err := processhelpers.Project(context.Background(), event.EventType, marshalEvent(t, event), eventvalidator.New(), activitymapper.NewActivityMapper())
	if err != nil || first.AssetType != "ACCOUNT" || first.AssetVersion != 2 || first.TenantID != "tenant" ||
		first.ActorID == nil || *first.ActorID != assetID || len(first.SemanticHash) != 64 {
		t.Fatalf("unexpected projection: %+v, %v", first, err)
	}

	event.Data.Data = json.RawMessage(`{"old":{"version":1},"new":{"version":2}}`)
	second, err := processhelpers.Project(context.Background(), event.EventType, marshalEvent(t, event), eventvalidator.New(), activitymapper.NewActivityMapper())
	if err != nil || second.AuditID != first.AuditID || second.SemanticHash != first.SemanticHash {
		t.Fatal("generic replay did not preserve logical identity", err)
	}

	if _, err := processhelpers.Project(context.Background(), "identity.account.changed.v1", marshalEvent(t, event), eventvalidator.New(), activitymapper.NewActivityMapper()); err == nil {
		t.Fatal("foreign event schema accepted")
	}
}

func TestOpaqueGenericActivityProjection(t *testing.T) {
	now := time.Now().UTC()
	data := coreevents.AuditActivity{
		OccurrenceID: eventID, TenantID: "tenant", Source: "identity", AssetType: "INVITATION",
		AssetID: assetID, SubjectAccountID: assetID, Operation: "QUEUED", OccurredAt: now,
		Data: json.RawMessage(`{"purpose":"ACCOUNT_SETUP","attempt":0}`),
	}
	event := coreevents.Envelope[coreevents.AuditActivity]{
		ProjectID: projectID, EventID: eventID, EventType: coreevents.AuditActivityEventType,
		Version: 1, AggregateID: assetID, OccurredAt: now, Data: data,
	}
	got, err := processhelpers.Project(context.Background(), event.EventType, marshalEvent(t, event), eventvalidator.New(), activitymapper.NewActivityMapper())
	if err != nil || got.AssetType != "INVITATION" || got.SubjectAccountID == nil ||
		*got.SubjectAccountID != assetID || string(got.Data) != `{"attempt":0,"purpose":"ACCOUNT_SETUP"}` {
		t.Fatalf("unexpected generic projection: %+v, %v", got, err)
	}
}
