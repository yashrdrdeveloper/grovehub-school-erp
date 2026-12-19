package bootstrap_test

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	sqlite3 "github.com/mattn/go-sqlite3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"grovehub/libs/platform/command"
	foundationperson "grovehub/services/foundation/client/person"
	bootstrapconstants "grovehub/services/identity/internal/app/bootstrap/constants"
	bootstrapimpl "grovehub/services/identity/internal/app/bootstrap/impl"
	configconstants "grovehub/services/identity/internal/app/config/constants"
	provisionconstants "grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision/constants"
)

type operatorDatabase struct{ db *gorm.DB }

func (database operatorDatabase) Business(context.Context) (*gorm.DB, func(), error) {
	return database.db, func() {}, nil
}
func (operatorDatabase) Audit(context.Context, *gorm.DB) (*gorm.DB, func(), error) {
	return nil, nil, errors.New("audit database is unavailable")
}
func (operatorDatabase) CurrentName(context.Context, *gorm.DB) (string, error) { return "", nil }

var _ command.Database[*gorm.DB] = operatorDatabase{}

var registerOperatorSQLite sync.Once

func TestOperatorRegistrationSupportsOptionalPersonClient(t *testing.T) {
	serviceWithoutClient := bootstrapimpl.NewOperatorRegistration(nil)
	if len(serviceWithoutClient.Commands(nil)) != 3 {
		t.Fatal("operator commands were not registered without a Foundation client")
	}
	if serviceWithoutClient.Migration().Run != nil {
		t.Fatal("nil migration was changed")
	}

	serviceWithClient := bootstrapimpl.NewOperatorRegistration(nil, func(context.Context) (foundationperson.Client, func(), error) {
		return nil, nil, nil
	})
	if len(serviceWithClient.Commands(nil)) != 3 {
		t.Fatal("operator commands were not registered with a Foundation client")
	}
}

func TestOperatorRegistrationPropagatesFoundationClientFactoryError(t *testing.T) {
	t.Setenv(configconstants.DatabaseURL, "sqlite::memory:")
	db := operatorDB(t)
	factoryErr := errors.New("Foundation client unavailable")
	called := false
	registration := bootstrapimpl.NewOperatorRegistrationWithFactories(nil, func(context.Context) (foundationperson.Client, func(), error) {
		called = true
		return nil, nil, factoryErr
	}, nil)
	cmd := registration.Commands(operatorDatabase{db: db})[bootstrapconstants.BootstrapAdminCommand]
	var diagnostics strings.Builder
	operatorInput(t)
	code := cmd.Run(context.Background(), operatorArgs(), &strings.Builder{}, &diagnostics)
	if code != 1 || !called || !strings.Contains(diagnostics.String(), "could not initialize Foundation Person accessor") {
		t.Fatalf("code=%d called=%v diagnostics=%q", code, called, diagnostics.String())
	}
}

func TestOperatorRegistrationBuildsFoundationAccessor(t *testing.T) {
	t.Setenv(configconstants.DatabaseURL, "sqlite::memory:")
	db := operatorDB(t)
	called := false
	registration := bootstrapimpl.NewOperatorRegistrationWithFactories(nil, func(context.Context) (foundationperson.Client, func(), error) {
		called = true
		return foundationClientStub{}, nil, nil
	}, nil)
	cmd := registration.Commands(operatorDatabase{db: db})[bootstrapconstants.BootstrapAdminCommand]
	operatorInput(t)
	code := cmd.Run(context.Background(), operatorArgs(), &strings.Builder{}, &strings.Builder{})
	if code != 1 || !called {
		t.Fatalf("code=%d factory called=%v, want failed database preflight after successful Accessor construction", code, called)
	}
}

type foundationClientStub struct{ foundationperson.Client }

func (foundationClientStub) ResolvePerson(context.Context, foundationperson.ResolvePersonRequest) (foundationperson.Person, error) {
	return foundationperson.Person{}, errors.New("person service is unavailable")
}

func operatorDB(t *testing.T) *gorm.DB {
	t.Helper()
	const driverName = "sqlite3_identity_operator"
	registerOperatorSQLite.Do(func() {
		sql.Register(driverName, &sqlite3.SQLiteDriver{ConnectHook: func(conn *sqlite3.SQLiteConn) error {
			if err := conn.RegisterFunc("hashtextextended", func(_ string, _ int64) int64 { return 1 }, true); err != nil {
				return err
			}
			if err := conn.RegisterFunc("pg_advisory_xact_lock_shared", func(_ int64) int64 { return 1 }, true); err != nil {
				return err
			}
			if err := conn.RegisterFunc("pg_advisory_xact_lock", func(_ int64) int64 { return 1 }, true); err != nil {
				return err
			}
			return conn.RegisterFunc("pg_advisory_xact_lock", func(_, _ int64) int64 { return 1 }, true)
		}})
	})
	sqlDB, err := sql.Open(driverName, "file:identity-operator?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	db, err := gorm.Open(sqlite.Dialector{Conn: sqlDB}, &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("ATTACH DATABASE ':memory:' AS identity").Error; err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"CREATE TABLE identity.accounts (tenant_id TEXT)",
		"CREATE TABLE identity.tenant_rbac_provision_receipts (tenant_id TEXT)",
		"CREATE TABLE identity.account_roles (tenant_id TEXT)",
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return db
}

func operatorInput(t *testing.T) *os.File {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(writer, "valid-password-123\n"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	previous := os.Stdin
	os.Stdin = reader
	t.Cleanup(func() {
		os.Stdin = previous
		_ = reader.Close()
	})
	return reader
}

func operatorArgs() []string {
	return []string{
		"--" + provisionconstants.EmailFlagName, "operator@example.com",
		"--" + provisionconstants.FirstNameFlagName, "Operator",
		"--" + provisionconstants.LastNameFlagName, "Account",
		"--" + provisionconstants.TenantFlagName, "00000000-0000-4000-8000-000000000001",
		"--" + provisionconstants.PasswordStdinFlagName,
		"--" + provisionconstants.ConfirmBootstrapFlagName,
	}
}
