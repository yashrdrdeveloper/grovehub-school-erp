package helpers_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"grovehub/services/audit/internal/app/strategies/command/helpers"
)

func TestRunJSONRejectsMissingParentContext(t *testing.T) {
	parsed := false
	executed := false
	var diagnostics strings.Builder
	code := helpers.RunJSON(nil, nil, io.Discard, &diagnostics, "replay:",
		func([]string, io.Writer) (struct{}, error) {
			parsed = true
			return struct{}{}, nil
		},
		func(context.Context, struct{}) (struct{}, error) {
			executed = true
			return struct{}{}, nil
		},
	)
	if code != 1 || !parsed || executed || !strings.Contains(diagnostics.String(), "context canceled") {
		t.Fatalf("code=%d parsed=%v executed=%v diagnostics=%q", code, parsed, executed, diagnostics.String())
	}
}
