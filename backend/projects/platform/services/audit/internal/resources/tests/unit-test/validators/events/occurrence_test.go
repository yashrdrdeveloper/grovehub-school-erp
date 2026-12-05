package events_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	coreevents "grovehub/libs/core/events"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	validator "grovehub/services/audit/internal/app/validators/events"
	validatorimpl "grovehub/services/audit/internal/app/validators/events/impl"
)

func TestOccurrenceVersionIdentity(t *testing.T) {
	const asset = "e93696cc-15f0-4e06-9577-0d5cfc2a83c8"
	data := coreevents.AuditActivity{
		TenantID: "school", Source: "foundation", AssetType: "PERSON", AssetID: asset,
		ActorID: asset, PersonID: asset, AssetVersion: 1, Operation: "CREATED",
		OccurredAt: time.Now().UTC(), Data: json.RawMessage(`{"new":{"name":"safe"},"old":null}`),
	}
	data.OccurrenceID = coreevents.VersionedAuditEventID(asset, data)
	if data.OccurrenceID == coreevents.VersionedAuditEventID("e93696cc-15f0-4e06-9577-0d5cfc2a83c9", data) {
		t.Fatal("different projects share a versioned event ID")
	}
	event := coreevents.Envelope[coreevents.AuditActivity]{
		ProjectID: asset, EventID: data.OccurrenceID, EventType: eventtypes.ActivityOccurred, Version: 1,
		AggregateID: asset, OccurredAt: data.OccurredAt, Data: data,
	}

	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validatorimpl.New().Occurrence(raw); err != nil {
		t.Fatal(err)
	}
	validated, err := validatorimpl.New().Occurrence(raw)
	if err != nil || string(validated.Data.Data) != `{"new":{"name":"safe"},"old":null}` {
		t.Fatalf("generic data not retained and canonicalized: %s, %v", validated.Data.Data, err)
	}

	event.EventID = asset
	event.Data.OccurrenceID = asset
	raw, err = json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validatorimpl.New().Occurrence(raw); !errors.Is(err, validator.ErrInvalidEvent) {
		t.Fatalf("invalid deterministic ID accepted: %v", err)
	}

	if _, err := validatorimpl.New().Occurrence([]byte("bad JSON")); !errors.Is(err, validator.ErrInvalidEvent) {
		t.Fatalf("malformed payload accepted: %v", err)
	}
}

func TestOccurrenceRejectsNonObjectOrOversizedGenericData(t *testing.T) {
	const asset = "e93696cc-15f0-4e06-9577-0d5cfc2a83c8"
	data := coreevents.AuditActivity{
		TenantID: "school", Source: "integration", AssetType: "CONNECTION", AssetID: asset,
		OccurrenceID: asset, Operation: "UPDATED", OccurredAt: time.Now().UTC(), Data: json.RawMessage(`[]`),
	}
	event := coreevents.Envelope[coreevents.AuditActivity]{ProjectID: asset, EventID: asset, EventType: eventtypes.ActivityOccurred, Version: 1, AggregateID: asset, OccurredAt: data.OccurredAt, Data: data}
	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validatorimpl.New().Occurrence(raw); !errors.Is(err, validator.ErrInvalidEvent) {
		t.Fatalf("non-object data accepted: %v", err)
	}
	data.Data = json.RawMessage(`{"large":"` + strings.Repeat("x", 512*1024) + `"}`)
	event.Data = data
	raw, err = json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validatorimpl.New().Occurrence(raw); !errors.Is(err, validator.ErrInvalidEvent) {
		t.Fatalf("oversized generic data accepted: %v", err)
	}
}
