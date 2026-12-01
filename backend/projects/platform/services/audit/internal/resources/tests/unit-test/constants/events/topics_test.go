package events_test

import (
	"testing"

	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/events/consumers/activity/helpers"
)

func TestEventTypes(t *testing.T) {
	for _, kind := range []string{events.ActivityOccurred, "finance.invoice.changed.v1", "new-service.asset.changed.v2"} {
		if !helpers.ValidEventType(kind) || helpers.DeliveryType(map[string]string{events.EventTypeMetadata: kind}) != kind {
			t.Fatalf("valid type rejected: %s", kind)
		}
	}
	for _, kind := range []string{"", "unversioned", "identity.account.changed.v0", "identity.account.changed.v01", "invalid event", "identity.*.v1"} {
		if helpers.ValidEventType(kind) || helpers.DeliveryType(map[string]string{events.EventTypeMetadata: kind}) != events.InvalidEventType {
			t.Fatalf("invalid type accepted: %s", kind)
		}
	}
	if helpers.DeliveryType(nil) != events.InvalidEventType {
		t.Fatal("missing event type accepted")
	}
}
