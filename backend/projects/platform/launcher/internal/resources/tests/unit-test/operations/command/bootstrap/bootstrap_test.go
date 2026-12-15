package bootstrap_test

import (
	"bytes"
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"grovehub/launcher/internal/src/operations/command/bootstrap"
)

func TestNewIdentityPersonClient(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec(regexp.QuoteMeta("SELECT gid, first_name, middle_name, last_name, status, version, search_details, create_idempotency_key, create_request_hash, created_at, updated_at FROM foundation.persons LIMIT 0")).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(regexp.QuoteMeta("SELECT person_gid, type, value, normalized_value, is_primary, is_verified, created_at, updated_at FROM foundation.person_contacts LIMIT 0")).WillReturnResult(sqlmock.NewResult(0, 0))
	client, err := bootstrap.NewIdentityPersonClient(db)
	if err != nil || client == nil {
		t.Fatalf("operator person client=%v err=%v", client, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRegisteredCommandsRejectInvalidInput(t *testing.T) {
	app, err := bootstrap.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"unknown"}, 2},
		{[]string{"serve", "extra"}, 2},
		{[]string{"migrate"}, 2},
		{[]string{"audit-replay"}, 1},
		{[]string{"audit-storage"}, 1},
		{[]string{"identity-bootstrap-admin"}, 1},
		{[]string{"identity-mail-reconcile"}, 1},
		{[]string{"identity-rbac-provision"}, 1},
		{[]string{"identity-rbac-migrate"}, 2},
	} {
		var output, diagnostics bytes.Buffer
		if code := app.Run(context.Background(), tc.args, &output, &diagnostics); code != tc.code || diagnostics.Len() == 0 {
			t.Fatalf("%v: code=%d diagnostics=%q", tc.args, code, diagnostics.String())
		}
	}
}
