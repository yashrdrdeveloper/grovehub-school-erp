package events_test

import (
	"testing"

	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/events/consumers/activity/helpers"
)

func TestTopics(t *testing.T) {
	topics := helpers.Catalog().Topics()
	if len(topics) != 9 {
		t.Fatalf("unexpected allowlist size: %d", len(topics))
	}
	for topic, kind := range topics {
		got, ok := helpers.Catalog().Topic(kind)
		if !ok || got != topic {
			t.Fatalf("reverse lookup: %s -> %s", kind, got)
		}
	}
	delete(topics, events.ActivityOccurredTopic)
	if _, ok := helpers.Catalog().Topic(events.ActivityOccurred); !ok {
		t.Fatal("caller modified the allowlist")
	}
	if _, ok := helpers.Catalog().Topic("unregistered"); ok {
		t.Fatal("unknown event type accepted")
	}
}
