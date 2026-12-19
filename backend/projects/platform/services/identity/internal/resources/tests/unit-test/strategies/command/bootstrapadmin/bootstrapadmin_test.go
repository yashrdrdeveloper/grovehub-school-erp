package bootstrapadmin_test

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io"
	"reflect"
	"testing"

	"gorm.io/gorm"

	coredb "grovehub/libs/core/database"
	"grovehub/libs/platform/command"
	foundationaccessor "grovehub/services/identity/internal/app/accessor/foundation"
	adminservice "grovehub/services/identity/internal/app/services/bootstrapadmin"
	"grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision"

	"grovehub/services/identity/internal/app/strategies/command/bootstrapadmin"
)

type databaseStub struct {
	db     *gorm.DB
	closed int
	err    error
}

func (database *databaseStub) Business(context.Context) (*gorm.DB, func(), error) {
	return database.db, func() { database.closed++ }, database.err
}
func (*databaseStub) Audit(context.Context, *gorm.DB) (*gorm.DB, func(), error) {
	return nil, nil, coredb.ErrMissingDatabase
}
func (*databaseStub) CurrentName(context.Context, *gorm.DB) (string, error) { return "", nil }

type provisioningStub struct {
	adminservice.Service
	factoryCalls int
	foundation   bool
}

func (service *provisioningStub) RunArgsWithDependencies(ctx context.Context, _ []string, _ io.Reader, _, _ io.Writer, factory provision.DependenciesFactory) error {
	service.factoryCalls++
	dependencies, closeDatabase, err := factory(ctx)
	if closeDatabase != nil {
		defer closeDatabase()
	}
	if err != nil {
		return err
	}
	if dependencies.Foundation != nil {
		service.foundation = true
		_, cleanup, err := dependencies.Foundation()
		if cleanup != nil {
			cleanup()
		}
		return err
	}
	return err
}

var _ command.Database[*gorm.DB] = (*databaseStub)(nil)
var _ adminservice.Service = (*provisioningStub)(nil)

func TestBootstrapAdmin(t *testing.T) {
	if code := bootstrapadmin.NewWithRunner(nil).Run(context.Background(), nil, io.Discard, io.Discard); code != 1 {
		t.Fatalf("missing runner exit code=%d", code)
	}
	for _, tc := range []struct {
		err  error
		code int
	}{
		{},
		{err: flag.ErrHelp},
		{err: errors.New("failure"), code: 1},
	} {
		var output, diagnostics bytes.Buffer
		args := []string{"--email", "operator@example.com"}
		strategy := bootstrapadmin.NewWithRunner(func(_ context.Context, got []string, input io.Reader, out, diag io.Writer) error {
			if !reflect.DeepEqual(got, args) || input == nil || out != &output || diag != &diagnostics {
				t.Fatal("operator arguments or streams were not forwarded")
			}

			return tc.err
		})

		if code := strategy.Run(context.Background(), args, &output, &diagnostics); code != tc.code {
			t.Fatalf("code=%d want=%d", code, tc.code)
		}
	}
}

func TestNewBuildsOperatorDependencies(t *testing.T) {
	database := &databaseStub{db: &gorm.DB{}}
	service := &provisioningStub{}
	factoryCalled := false
	cmd := bootstrapadmin.New(database, func(context.Context) (foundationaccessor.Accessor, func(), error) {
		factoryCalled = true
		return nil, nil, nil
	}, service)
	if code := cmd.Run(context.Background(), nil, io.Discard, io.Discard); code != 0 {
		t.Fatalf("Run returned %d", code)
	}
	if service.factoryCalls != 1 || !service.foundation || !factoryCalled || database.closed != 1 {
		t.Fatalf("dependencies not composed and closed: service=%+v factory=%v database=%+v", service, factoryCalled, database)
	}
}

func TestNewRejectsMissingDatabase(t *testing.T) {
	service := &provisioningStub{}
	cmd := bootstrapadmin.New(nil, nil, service)
	if code := cmd.Run(context.Background(), nil, io.Discard, io.Discard); code != 1 {
		t.Fatalf("Run returned %d, want 1", code)
	}
}

func TestNewReturnsDatabaseOpenFailure(t *testing.T) {
	database := &databaseStub{err: errors.New("database unavailable")}
	service := &provisioningStub{}
	cmd := bootstrapadmin.New(database, nil, service)
	if code := cmd.Run(context.Background(), nil, io.Discard, io.Discard); code != 1 {
		t.Fatalf("Run returned %d, want 1", code)
	}
	if database.closed != 1 {
		t.Fatalf("database close calls=%d want=1", database.closed)
	}
}
