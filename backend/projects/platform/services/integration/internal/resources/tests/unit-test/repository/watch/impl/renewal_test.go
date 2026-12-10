package impl_test

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"grovehub/services/integration/internal/app/repository/webhooksubscription/impl"
)

func TestWatchRenewalRejectsInvalidPageSize(t *testing.T) {
	repo := impl.NewWatchRepository(nil)
	for _, limit := range []int{-1, 0, 501} {
		if _, err := repo.ExpiringWatchesAfter(context.Background(), time.Now(), "", limit); err == nil {
			t.Fatalf("invalid page size accepted: %d", limit)
		}
	}
}

func TestWatchRenewalFiltersBeforeLimit(t *testing.T) {
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: raw}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	before := time.Now().UTC()
	repo := impl.NewWatchRepository(db)
	mock.ExpectQuery("SELECT c\\.\\* FROM .*integration.*connections.*JOIN integration\\.webhook_subscriptions.*WHERE.*c\\.provider.*c\\.status.*w\\.resource.*w\\.status.*w\\.expires_at.*ORDER BY c\\.id LIMIT").
		WithArgs("GMAIL", "ACTIVE", "GMAIL_MAILBOX", "ACTIVE", before, 500).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("connection"))
	rows, err := repo.ExpiringWatches(context.Background(), before)
	if err != nil || len(rows) != 1 || rows[0].ID != "connection" {
		t.Fatalf("unexpected watch results: %v, %v", rows, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
