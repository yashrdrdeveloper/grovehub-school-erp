package impl_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	repository "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/repository/connection/impl"
)

func TestCredentialUpdateRequiresExistingRow(t *testing.T) {
	injected := errors.New("database unavailable")
	for _, tc := range []struct {
		name  string
		rows  int64
		dbErr error
		want  error
	}{
		{"updated", 1, nil, nil},
		{"missing", 0, nil, repository.ErrConnectionNotFound},
		{"database error", 0, injected, injected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			now := time.Now().UTC()
			mock.ExpectQuery(`SELECT \* FROM .*connections.*WHERE id = \$1 LIMIT \$2`).
				WithArgs("connection", 1).
				WillReturnRows(sqlmock.NewRows([]string{"id", "tenant_id", "owner_gid", "provider", "status", "created_at", "updated_at"}).
					AddRow("connection", "tenant", "owner", "GMAIL", "ACTIVE", now, now))
			db, err := gorm.Open(postgres.New(postgres.Config{Conn: raw}), &gorm.Config{
				DisableAutomaticPing:   true,
				SkipDefaultTransaction: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			expect := mock.ExpectExec("UPDATE .*oauth_credentials.*SET .*ciphertext.*updated_at.*WHERE .*connection_id").
				WithArgs([]byte("encrypted"), sqlmock.AnyArg(), "connection")
			if tc.dbErr != nil {
				expect.WillReturnError(tc.dbErr)
			} else {
				expect.WillReturnResult(sqlmock.NewResult(0, tc.rows))
			}
			err = impl.NewConnectionRepository(db).UpdateCredential(context.Background(), "connection", []byte("encrypted"))
			if !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
