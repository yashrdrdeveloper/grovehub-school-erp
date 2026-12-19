package bootstrap_test

import (
	"bytes"
	"context"
	"testing"

	"grovehub/launcher/internal/src/operations/command/bootstrap"
)

func TestNewIdentityFoundationClientRequiresFoundationRuntimeURL(t *testing.T) {
	t.Setenv("FOUNDATION_DATABASE_URL", "")
	client, cleanup, err := bootstrap.NewIdentityFoundationClient(context.Background())
	if cleanup != nil {
		cleanup()
	}
	if err == nil || client != nil {
		t.Fatalf("operator person client=%v err=%v, want missing Foundation runtime URL", client, err)
	}
}

func TestRegisteredCommandsRejectInvalidInput(t *testing.T) {
	app, err := bootstrap.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"unknown"}, 2},
		{[]string{"serve", "extra"}, 2},
		{[]string{"migrate"}, 2},
		{[]string{"audit-replay"}, 1},
		{[]string{"audit-storage"}, 1},
		{[]string{"identity-bootstrap-admin"}, 1},
		{[]string{"identity-mail-reconcile"}, 1},
		{[]string{"identity-rbac-provision"}, 1},
		{[]string{"identity-rbac-migrate"}, 2},
	} {
		var output, diagnostics bytes.Buffer
		if code := app.Run(context.Background(), tc.args, &output, &diagnostics); code != tc.code || diagnostics.Len() == 0 {
			t.Fatalf("%v: code=%d diagnostics=%q", tc.args, code, diagnostics.String())
		}
	}
}
