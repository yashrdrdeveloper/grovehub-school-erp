package impl_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	bootstrapimpl "grovehub/launcher/internal/src/bootstrap/impl"
)

func TestRuntimeDatabaseManagerCachesAndComparesDatabaseIdentity(t *testing.T) {
	started := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	first, firstMock := identityDatabase(t, "groovehub", "127.0.0.1", 5432, started)
	second, secondMock := identityDatabase(t, "groovehub", "127.0.0.1", 5432, started)
	cleanup := &helpers.Cleanup{}
	openCalls := 0
	manager := bootstrapimpl.NewRuntimeDatabaseManager(func(ctx context.Context, service string) (*gorm.DB, error) {
		if ctx.Err() != nil {
			t.Fatalf("opener received canceled context: %v", ctx.Err())
		}
		openCalls++
		if service == "registry" {
			return first, nil
		}
		return second, nil
	}, cleanup, make(map[string]*gorm.DB))

	got, err := manager.Open(context.Background(), "registry")
	if err != nil || got != first {
		t.Fatalf("registry database=%v err=%v", got, err)
	}
	got, err = manager.Open(context.Background(), "registry")
	if err != nil || got != first || openCalls != 1 {
		t.Fatalf("cached registry database=%v err=%v opener calls=%d", got, err, openCalls)
	}
	got, err = manager.Open(context.Background(), "identity")
	if err != nil || got != second || openCalls != 2 {
		t.Fatalf("identity database=%v err=%v opener calls=%d", got, err, openCalls)
	}
	if err := cleanup.CloseContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := firstMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if err := secondMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeDatabaseManagerRejectsDifferentPostgreSQLIdentityAndClosesOwnedPools(t *testing.T) {
	started := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	first, firstMock := identityDatabase(t, "groovehub", "127.0.0.1", 5432, started)
	second, secondMock := identityDatabase(t, "another_database", "127.0.0.1", 5432, started)
	cleanup := &helpers.Cleanup{}
	manager := bootstrapimpl.NewRuntimeDatabaseManager(func(_ context.Context, service string) (*gorm.DB, error) {
		if service == "registry" {
			return first, nil
		}
		return second, nil
	}, cleanup, make(map[string]*gorm.DB))
	if _, err := manager.Open(context.Background(), "registry"); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Open(context.Background(), "identity"); err == nil || err.Error() != fmt.Sprintf(bootstrapconstants.DatabaseIdentityMismatch, "registry", "identity") {
		t.Fatalf("identity mismatch error=%v", err)
	}
	if err := cleanup.CloseContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := firstMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if err := secondMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeDatabaseManagerRejectsNilContextUnknownServiceAndNilPool(t *testing.T) {
	cleanup := &helpers.Cleanup{}
	manager := bootstrapimpl.NewRuntimeDatabaseManager(func(context.Context, string) (*gorm.DB, error) {
		var db *gorm.DB
		return db, nil
	}, cleanup, make(map[string]*gorm.DB))
	if _, err := manager.Open(nil, "registry"); err == nil {
		t.Fatal("nil context accepted")
	}
	if _, err := manager.Open(context.Background(), "unknown"); err == nil {
		t.Fatal("unknown service accepted")
	}
	if _, err := manager.Open(context.Background(), "registry"); err == nil {
		t.Fatal("typed-nil database accepted")
	}
	if err := cleanup.CloseContext(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func identityDatabase(t *testing.T, database, address string, port int, started time.Time) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: raw}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(regexp.QuoteMeta(bootstrapconstants.DatabaseIdentityQuery)).WillReturnRows(
		sqlmock.NewRows([]string{"database", "address", "port", "started_at"}).AddRow(database, address, port, started),
	)
	mock.ExpectClose()
	t.Cleanup(func() { _ = raw.Close() })
	return db, mock
}
