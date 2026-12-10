package impl_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/repository/rejectedevent/impl"
)

func TestRecordRejection(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	repository := impl.New(db)
	payload := []byte("private content")
	digest := sha256.Sum256([]byte("kind\x00INVALID_EVENT\x00private content"))
	fingerprint := hex.EncodeToString(digest[:])
	query := "INSERT INTO audit.rejected_events"
	mock.ExpectExec(query).WithArgs(fingerprint, "kind", "INVALID_EVENT", len(payload)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(query).WithArgs(fingerprint, "kind", "INVALID_EVENT", len(payload)).WillReturnResult(sqlmock.NewResult(0, 0))
	failure := errors.New("storage unavailable")
	mock.ExpectExec(query).WithArgs(fingerprint, "kind", "INVALID_EVENT", len(payload)).WillReturnError(failure)
	for i := 0; i < 2; i++ {
		if err := repository.Record(context.Background(), "kind", payload, "INVALID_EVENT"); err != nil {
			t.Fatal(err)
		}
	}
	if err := repository.Record(context.Background(), "kind", payload, "INVALID_EVENT"); !errors.Is(err, failure) {
		t.Fatalf("storage error suppressed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
