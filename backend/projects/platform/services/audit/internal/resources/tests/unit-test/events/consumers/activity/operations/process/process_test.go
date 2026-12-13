package process_test

import (
	"context"
	"testing"

	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	processimpl "grovehub/services/audit/internal/app/events/consumers/activity/operations/process/impl"
)

func TestProcessRejectsMissingStrategy(t *testing.T) {
	operation := processimpl.New(nil)
	if _, err := operation.Process(context.Background(), "activity", messaging.Message{}); err == nil {
		t.Fatal("Process accepted a missing strategy")
	}
}
