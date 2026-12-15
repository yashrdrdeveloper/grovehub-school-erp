package bootstrap_test

import (
	"context"
	"database/sql"
	"errors"
	messaging "grovehub/services/infrastructure/client/messaging"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	bootstrap "grovehub/services/foundation/internal/app/bootstrap/impl"
)

func TestOperatorMigrationDatabaseBoundaries(t *testing.T) {
	migration := bootstrap.NewOperatorBootstrap().Migration().Run
	if migration == nil {
		t.Fatal("missing migration")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := migration(ctx, nil); err == nil {
		t.Fatal("accepted nil database")
	}
	// A configured GORM session without a SQL pool exercises the access error.
	if err := migration(ctx, &gorm.DB{Config: &gorm.Config{}}); err == nil {
		t.Fatal("accepted missing pool")
	}
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	// A canceled context prevents migration writes while exercising the migration boundary.
	if err := migration(ctx, gormDB); err == nil {
		t.Fatal("canceled migration succeeded")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

type eventStore struct{}

func (eventStore) Enqueue(context.Context, messaging.Event) error { return nil }

func TestOperatorPersonClient(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	g, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bootstrap.NewOperatorPersonClient(nil, eventStore{}); err == nil {
		t.Fatal("missing database accepted")
	}
	if _, err := bootstrap.NewOperatorPersonClient(g, nil); err == nil {
		t.Fatal("missing store accepted")
	}
	if _, err := bootstrap.NewOperatorPersonClient(&gorm.DB{Config: &gorm.Config{}}, eventStore{}); err == nil {
		t.Fatal("missing statement accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := bootstrap.NewOperatorPersonClient(g.WithContext(ctx), eventStore{}); err == nil {
		t.Fatal("canceled context accepted")
	}
	invalid := &gorm.DB{Statement: &gorm.Statement{}}
	if _, err := bootstrap.NewOperatorPersonClient(invalid, eventStore{}); err == nil {
		t.Fatal("missing context accepted")
	}
	mock.ExpectExec("SELECT .* FROM foundation.persons").WillReturnError(errors.New("schema unavailable"))
	if _, err := bootstrap.NewOperatorPersonClient(g, eventStore{}); err == nil {
		t.Fatal("missing schema accepted")
	}
	mock.ExpectExec("SELECT .* FROM foundation.persons").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("SELECT .* FROM foundation.person_contacts").WillReturnResult(sqlmock.NewResult(0, 0))
	client, err := bootstrap.NewOperatorPersonClient(g, eventStore{})
	if err != nil || client == nil {
		t.Fatalf("client=%v error=%v", client, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

type poolMethods = gorm.ConnPool
type failingPool struct{ poolMethods }

func (failingPool) GetDBConn() (*sql.DB, error) { return nil, errors.New("pool unavailable") }

func TestMigrationRejectsUnavailablePool(t *testing.T) {
	db := &gorm.DB{Config: &gorm.Config{ConnPool: failingPool{}}, Statement: &gorm.Statement{}}
	if err := bootstrap.NewOperatorBootstrap().Migration().Run(context.Background(), db); err == nil {
		t.Fatal("missing pool accepted")
	}
}
