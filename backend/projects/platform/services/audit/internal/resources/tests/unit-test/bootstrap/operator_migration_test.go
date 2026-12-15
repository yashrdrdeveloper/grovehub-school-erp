package bootstrap_test

import (
	"context"
	replay "grovehub/services/audit/internal/app/dto/replay"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	bootstrap "grovehub/services/audit/internal/app/bootstrap/impl"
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

func TestOperatorReplayRejectsMissingDependencies(t *testing.T) {
	_, err := bootstrap.Replay(context.Background(), nil, nil, replay.Request{})
	if err == nil {
		t.Fatal("missing replay dependencies accepted")
	}
	if bootstrap.NewOperatorBootstrapWithReplaySourceFactory(nil).Name() == "" {
		t.Fatal("missing registration")
	}
}
