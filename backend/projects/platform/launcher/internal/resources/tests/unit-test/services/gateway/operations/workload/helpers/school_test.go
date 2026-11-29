package helpers_test

import (
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/helpers"
)

func TestValidSchoolID(t *testing.T) {
	if !helpers.ValidSchoolID("10000000-0000-4000-8000-000000000001") {
		t.Fatal("canonical UUID rejected")
	}
	for _, value := range []string{"", "bad", "00000000-0000-0000-0000-000000000000", "10000000-0000-4000-8000-00000000000A"} {
		if helpers.ValidSchoolID(value) {
			t.Fatal("invalid UUID accepted")
		}
	}
}
