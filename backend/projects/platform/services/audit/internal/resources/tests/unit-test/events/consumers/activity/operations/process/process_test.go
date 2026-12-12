package process_test

import (
	"context"
	"testing"

	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	serviceimpl "grovehub/services/audit/internal/app/events/consumers/activity/operations/process"
)

func TestProcessRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.ProcessOperation{}
	if _, err := operation.Process(context.Background(), "activity", messaging.Message{}); err == nil {
		t.Fatal("Process accepted a missing strategy")
	}
}
