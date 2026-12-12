package helpers_test

import (
	"context"
	"testing"

	replaydto "grovehub/services/audit/internal/app/dto/replay"
	"grovehub/services/audit/internal/app/strategies/command/auditreplay/helpers"
)

func TestReplayRejectsInvalidRequestBeforePersistence(t *testing.T) {
	if _, err := helpers.Replay(context.Background(), nil, nil, replaydto.Request{}); err == nil {
		t.Fatal("invalid replay request was accepted")
	}
}
