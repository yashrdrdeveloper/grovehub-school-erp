package unit_test

import (
	"bytes"
	"context"
	"testing"

	"grovehub/launcher"
)

func TestUnknownCommandDoesNotRequireDatabase(t *testing.T) {
	output, diagnostics := &bytes.Buffer{}, &bytes.Buffer{}
	code := launcher.ExecuteContext(context.Background(), []string{"unknown"}, output, diagnostics)
	if code != 2 || diagnostics.Len() == 0 {
		t.Fatalf("code=%d diagnostics=%q", code, diagnostics.String())
	}
}
