package helpers_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	coreevents "grovehub/libs/core/events"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/events/identity"
	helpers "grovehub/services/audit/internal/app/events/projection"
)

const projectID = "11111111-1111-4111-8111-111111111111"
const assetID = "22222222-2222-4222-8222-222222222222"
const eventID = "33333333-3333-4333-8333-333333333333"
const secondID = "44444444-4444-4444-8444-444444444444"

func marshalEvent(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestVersionedProjectionsDeduplicate(t *testing.T) {
	for _, tc := range []struct{ kind, asset, source string }{
		{"identity.account.changed.v1", "ACCOUNT", "identity"},
		{"identity.account.registration.changed.v1", "ACCOUNT", "identity"},
		{"identity.account.metadata.changed.v1", "ACCOUNT", "identity"},
		{"identity.account.authority.changed.v1", "ACCOUNT", "identity"},
		{"identity.role.changed.v1", "ROLE", "identity"},
		{"identity.role.metadata.changed.v1", "ROLE", "identity"},
		{"identity.approval.changed.v1", "APPROVAL", "identity"},
		{"finance.invoice.changed.v1", "INVOICE", "finance"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			event := coreevents.Envelope[producer.Projection]{
				ProjectID: projectID, EventID: eventID, EventType: tc.kind, Version: 1,
				AggregateID: assetID, OccurredAt: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
				Data: producer.Projection{
					TenantID: "tenant", Source: tc.source, AssetType: tc.asset,
					Operation: "UPDATED", AssetVersion: 2,
					ActorID: ptr(assetID), PersonID: ptr(assetID),
					Data: json.RawMessage(`{"new":{"version":2},"old":{"version":1}}`),
				},
			}
			first, err := helpers.Project(context.Background(), tc.kind, marshalEvent(t, event))
			if err != nil || first.AssetType != tc.asset || first.AssetVersion != 2 || first.TenantID != "tenant" ||
				first.ActorID == nil || *first.ActorID != assetID || first.PersonID == nil || len(first.SemanticHash) != 64 {
				t.Fatalf("unexpected projection: %+v, %v", first, err)
			}
			event.EventID = secondID
			event.Data.Data = json.RawMessage(`{"old":{"version":1},"new":{"version":2}}`)
			second, err := helpers.Project(context.Background(), tc.kind, marshalEvent(t, event))
			if err != nil || second.AuditID != first.AuditID || second.SemanticHash != first.SemanticHash || second.SourceEventID != secondID {
				t.Fatal("logical replay did not preserve identity", err)
			}
			event.Data.Source = "foreign"
			if _, err := helpers.Project(context.Background(), tc.kind, marshalEvent(t, event)); err == nil {
				t.Fatal("foreign source accepted")
			}
		})
	}
}

func ptr(value string) *string { return &value }

func TestOccurrenceProjection(t *testing.T) {
	now := time.Now().UTC()
	for _, data := range []producer.Activity{
		{TenantID: "tenant", Source: "identity", AssetType: "ACCOUNT", AssetID: assetID, ActorID: assetID, SubjectAccountID: assetID, Operation: "LOGIN_SUCCEEDED", OccurrenceID: eventID, OccurredAt: now},
		{TenantID: "tenant", Source: "foundation", AssetType: "PERSON", AssetID: assetID, ActorID: assetID, PersonID: assetID, Operation: "UPDATED", AssetVersion: 2, OccurredAt: now},
	} {
		if data.AssetVersion > 0 {
			data.OccurrenceID = identity.VersionEventID(projectID, data)
		}
		event := coreevents.Envelope[producer.Activity]{
			ProjectID: projectID, EventID: data.OccurrenceID, EventType: eventtypes.ActivityOccurred,
			Version: 1, AggregateID: assetID, OccurredAt: now, Data: data,
		}
		got, err := helpers.Project(context.Background(), event.EventType, marshalEvent(t, event))
		if err != nil || got.AssetVersion != data.AssetVersion || got.Source != data.Source || string(got.Data) != "{}" {
			t.Fatalf("unexpected occurrence: %+v, %v", got, err)
		}
		if data.AssetVersion == 0 {
			if got.OccurrenceID == nil || *got.OccurrenceID != data.OccurrenceID || got.SubjectAccountID == nil || *got.SubjectAccountID != assetID {
				t.Fatal("account occurrence missing identity")
			}
		} else if got.OccurrenceID != nil || got.SubjectAccountID != nil || got.PersonID == nil {
			t.Fatal("versioned person occurrence has incorrect identity")
		}
		event.Data.Operation = "invalid operation"
		if _, err := helpers.Project(context.Background(), event.EventType, marshalEvent(t, event)); err == nil {
			t.Fatal("malformed occurrence operation accepted")
		}
	}
}

func TestInvitationProjection(t *testing.T) {
	event := coreevents.Envelope[producer.Projection]{
		ProjectID: projectID, EventID: eventID, EventType: "identity.invitation.delivery.changed.v1",
		Version: 1, AggregateID: secondID, OccurredAt: time.Now().UTC(),
		Data: producer.Projection{
			TenantID: "tenant", Source: "identity", AssetType: "INVITATION",
			Operation: "QUEUED", AssetVersion: 1, SubjectAccountID: ptr(assetID),
			Data: json.RawMessage(`{"purpose":"ACCOUNT_SETUP","attempt":0}`),
		},
	}
	got, err := helpers.Project(context.Background(), event.EventType, marshalEvent(t, event))
	if err != nil || got.AssetType != "INVITATION" || got.AssetVersion != 1 || got.SubjectAccountID == nil ||
		*got.SubjectAccountID != assetID || strings.Contains(string(got.Data), "tenant") {
		t.Fatalf("unexpected invitation: %+v, %v", got, err)
	}
	event.Data.AssetVersion = 0
	if _, err := helpers.Project(context.Background(), event.EventType, marshalEvent(t, event)); err == nil {
		t.Fatal("zero version accepted")
	}
}
