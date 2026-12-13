package activity_test

import (
	"encoding/json"
	"testing"
	"time"

	coreevents "grovehub/libs/core/events"
	"grovehub/services/audit/internal/app/constants/events"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity/impl"
)

func TestFromEventPreservesActivityFieldsAndOccurrenceVersionSemantics(t *testing.T) {
	at := time.Date(2026, 12, 1, 1, 2, 3, 4, time.FixedZone("offset", 3600))
	id := "11111111-1111-4111-8111-111111111111"
	data := coreevents.AuditActivity{
		TenantID: id, Source: "identity", AssetType: "ACCOUNT", AssetID: id,
		OccurrenceID: id, AssetVersion: 7, ActorID: id, PersonID: id,
		SubjectAccountID: id, Operation: "UPDATED", OccurredAt: at,
		Data: json.RawMessage(`{"ok":true}`),
	}
	entry := activitymapper.NewActivityMapper().FromEvent(coreevents.Envelope[coreevents.AuditActivity]{
		ProjectID: id, EventID: "event-1", Data: data,
	})
	if entry.ProjectID != id || entry.SourceEventID != "event-1" || entry.TenantID != id ||
		entry.AssetType != data.AssetType || entry.AssetID != id || entry.AuditType != events.ActivityOccurred ||
		entry.Operation != data.Operation || entry.Source != data.Source || entry.OccurrenceID != nil ||
		entry.AssetVersion != 7 || entry.ActorID == nil || *entry.ActorID != id ||
		entry.PersonID == nil || *entry.PersonID != id || entry.SubjectAccountID == nil ||
		*entry.SubjectAccountID != id || string(entry.Data) != string(data.Data) || !entry.OccurredAt.Equal(at.UTC()) {
		t.Fatalf("event mapping changed fields or versioned occurrence semantics: %+v", entry)
	}
}
