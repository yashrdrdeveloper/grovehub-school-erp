package events_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	coreevents "grovehub/libs/core/events"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/events/identity"
	validator "grovehub/services/audit/internal/app/validators/events"
	validatorimpl "grovehub/services/audit/internal/app/validators/events/impl"
)

func TestOccurrenceVersionIdentity(t *testing.T) {
	const asset = "e93696cc-15f0-4e06-9577-0d5cfc2a83c8"
	data := producer.Activity{
		TenantID: "school", Source: "foundation", AssetType: "PERSON", AssetID: asset,
		ActorID: asset, PersonID: asset, AssetVersion: 1, Operation: "CREATED",
		OccurredAt: time.Now().UTC(),
	}
	data.OccurrenceID = identity.VersionEventID(asset, data)
	if data.OccurrenceID == identity.VersionEventID("e93696cc-15f0-4e06-9577-0d5cfc2a83c9", data) {
		t.Fatal("different projects share a versioned event ID")
	}
	event := coreevents.Envelope[producer.Activity]{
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
