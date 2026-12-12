package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/audit/internal/app/dto/replay"
	serviceimpl "grovehub/services/audit/internal/app/services/replay/operations/replay/impl"
)

func TestReplayRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.ReplayOperation{}
	if _, err := operation.Replay(context.Background(), dto.Request{}); err == nil {
		t.Fatal("Replay accepted a missing strategy")
	}
}
