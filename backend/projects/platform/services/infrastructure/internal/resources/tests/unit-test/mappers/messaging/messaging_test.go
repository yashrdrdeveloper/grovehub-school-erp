package messaging_test

import (
	"encoding/json"
	"testing"
	"time"

	coreevents "grovehub/libs/core/events"
	messagingconstants "grovehub/services/infrastructure/client/messaging/constants"
	domain "grovehub/services/infrastructure/internal/app/constants/domain"
	mapperimpl "grovehub/services/infrastructure/internal/app/mappers/messaging/impl"
)

func TestMessagingProjectionPreservesMetadataPayloadAndCallerTimestamp(t *testing.T) {
	payload := []byte(`{"value":1}`)
	now := time.Date(2026, 10, 11, 12, 13, 14, 987654321, time.FixedZone("offset", 3*60*60))
	event := coreevents.Event{
		EventID: "event-1", Topic: "activity", Payload: payload,
		Metadata: map[string]string{
			messagingconstants.ScopeLevel: "TENANT",
			messagingconstants.ProjectID:  "project-1",
			messagingconstants.TenantID:   "tenant-1",
			"custom":                      "value",
		},
	}
	got, err := mapperimpl.New().ToEntity(event, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.ScopeLevel != "TENANT" || got.ProjectID != "project-1" || got.TenantID != "tenant-1" || got.EventID != event.EventID || got.Topic != event.Topic || string(got.Payload) != string(payload) {
		t.Fatalf("messaging projection mismatch: %#v", got)
	}
	if got.Status != domain.MessagingPending || !got.NextAttemptAt.Equal(now) || got.NextAttemptAt.Location() != now.Location() || got.NextAttemptAt.Nanosecond() != now.Nanosecond() {
		t.Fatalf("initial status or caller timestamp changed: %#v", got)
	}
	var metadata map[string]string
	if err := json.Unmarshal(got.Metadata, &metadata); err != nil {
		t.Fatal(err)
	}
	if len(metadata) != len(event.Metadata) || metadata["custom"] != "value" || metadata[messagingconstants.TenantID] != "tenant-1" {
		t.Fatalf("metadata JSON changed: %#v", metadata)
	}

	got, err = mapperimpl.New().ToEntity(coreevents.Event{EventID: "empty", Topic: "topic"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Metadata) != "null" {
		t.Fatalf("nil metadata JSON changed: %s", got.Metadata)
	}
}
