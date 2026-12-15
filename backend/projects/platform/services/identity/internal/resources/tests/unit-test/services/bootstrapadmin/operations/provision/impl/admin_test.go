package impl_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	provision "grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision/impl"
)

func TestProvisionRequiresExplicitConfirmation(t *testing.T) {
	var output, diagnostics bytes.Buffer
	err := provision.New().RunArgsWithDependencies(context.Background(), []string{"--password-stdin"}, strings.NewReader("unused"), &output, &diagnostics, nil)
	if err == nil || !strings.Contains(err.Error(), "confirm") {
		t.Fatalf("unconfirmed bootstrap should be rejected before dependency creation, got %v", err)
	}
}
