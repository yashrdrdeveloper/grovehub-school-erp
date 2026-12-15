package auditstorage_test

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"gorm.io/gorm"

	storage "grovehub/services/audit/internal/app/dto/storage"
	constants "grovehub/services/audit/internal/app/services/storage/diagnostics/constants"
	"grovehub/services/audit/internal/app/strategies/command/auditstorage/helpers"
	auditstorage "grovehub/services/audit/internal/app/strategies/command/auditstorage/impl"
	"grovehub/services/audit/internal/resources/tests/helpers/operatorfixture"
)

func TestAuditStorage(t *testing.T) {
	required := []string{"--database", "audit"}
	for _, tc := range []struct {
		name, stage string
		args        []string
		code        int
		closed      []string
	}{
		{name: "help", args: []string{"--help"}},
		{name: "bad flag", args: []string{"--bad"}, code: 1},
		{name: "missing database", code: 1},
		{name: "open failure", args: required, stage: "open", code: 1},
		{name: "inspection failure", args: required, stage: "inspect", code: 1, closed: []string{"audit"}},
		{name: "success", args: required, stage: "success", closed: []string{"audit"}},
		{name: "output failure", args: required, stage: "output", code: 1, closed: []string{"audit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture.New(t)
			if tc.stage == "open" {
				f.ExpectAudit(nil, fixture.Failure)
			} else if tc.stage != "" {
				f.ExpectAudit(nil, nil)
			}

			strategy := auditstorage.NewWithInspector(f.Mock, func(_ context.Context, db *gorm.DB, expected string) ([]storage.StorageTable, error) {
				if db != f.AuditDB || expected != "audit" {
					t.Fatal("incorrect audit scope")
				}
				if tc.stage == "inspect" {
					return nil, fixture.Failure
				}

				return []storage.StorageTable{{Name: "activities", TotalBytes: 123}}, nil
			})
			var output io.Writer = &f.Output
			if tc.stage == "output" {
				output = fixture.Writer{}
			}
			code := strategy.Run(context.Background(), tc.args, output, &f.Diagnostics)
			if code != tc.code || !reflect.DeepEqual(f.Closed, tc.closed) {
				t.Fatalf("code=%d cleanup=%v diagnostics=%s", code, f.Closed, f.Diagnostics.String())
			}
			if tc.stage == "success" && !strings.Contains(f.Output.String(), "activities") {
				t.Fatal("JSON result missing")
			}
		})
	}
}

// The production inspection adapter must reject a missing database without
// opening a connection or returning any storage records.
func TestInspectRequiresDatabase(t *testing.T) {
	tables, err := helpers.Inspect(context.Background(), nil, "audit")
	if !errors.Is(err, constants.ErrDatabaseRequired) {
		t.Fatalf("expected database-required error, got %v", err)
	}
	if len(tables) != 0 {
		t.Fatalf("expected no storage records, got %v", tables)
	}
}
