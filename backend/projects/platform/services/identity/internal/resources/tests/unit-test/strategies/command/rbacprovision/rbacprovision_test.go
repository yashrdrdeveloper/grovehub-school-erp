package rbacprovision_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"testing"

	"grovehub/services/identity/internal/app/strategies/command/rbacprovision"
)

func TestRBACProvision(t *testing.T) {
	if code := rbacprovision.NewWithRunner(nil).Run(context.Background(), nil, io.Discard, io.Discard); code != 1 {
		t.Fatalf("missing runner exit code=%d", code)
	}
	for _, tc := range []struct {
		err  error
		code int
	}{
		{},
		{err: errors.New("failure"), code: 1},
	} {
		var output, diagnostics bytes.Buffer
		args := []string{"bootstrap", "--tenant-id", "school"}
		strategy := rbacprovision.NewWithRunner(func(_ context.Context, got []string, out, diag io.Writer) error {
			if !reflect.DeepEqual(got, args) || out != &output || diag != &diagnostics {
				t.Fatal("operator arguments or streams were not forwarded")
			}

			return tc.err
		})

		if code := strategy.Run(context.Background(), args, &output, &diagnostics); code != tc.code {
			t.Fatalf("code=%d want=%d", code, tc.code)
		}
	}
}
