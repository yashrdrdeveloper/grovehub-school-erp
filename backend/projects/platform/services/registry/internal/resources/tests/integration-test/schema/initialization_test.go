package schema_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	initialization "grovehub/services/registry/internal/app/strategies/command/bootstrapadmin/initialization"
	"grovehub/services/registry/internal/resources/migrations"
)

func TestOfflineAdministratorInitialization(t *testing.T) {
	dsn := os.Getenv("REGISTRY_TEST_DSN")
	if dsn == "" {
		t.Skip("requires a disposable Registry PostgreSQL database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var name string
	if err := db.Raw("SELECT current_database()").Scan(&name).Error; err != nil || name != "groovehub_registry_test" {
		t.Fatal("disposable Registry database required")
	}
	if err := migrations.Migrate(context.Background(), raw); err != nil {
		t.Fatal(err)
	}
	key, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	input := initialization.Input{Issuer: "operator", Subject: "initial-administrator", KeyID: "operator-key", PublicKey: base64.RawURLEncoding.EncodeToString(key), ValidFrom: now.Add(-time.Minute), ValidUntil: now.Add(time.Hour)}
	rollback := errors.New("rollback test")
	err = coredatabase.RunTransaction(context.Background(), db, func(tx context.Context) error {
		id, err := initialization.Initialize(tx, db, input)
		if err != nil || id == "" {
			t.Fatalf("initialization: %q %v", id, err)
		}
		if _, err := initialization.Initialize(tx, db, input); !errors.Is(err, initialization.ErrAlreadyInitialized) {
			t.Fatalf("second initialization: %v", err)
		}
		var grants int64
		if err := coredatabase.TransactionDB(tx, db).Table("registry.workload_grants").Where("workload_id = ?", id).Count(&grants).Error; err != nil || grants != 9 {
			t.Fatalf("grants=%d error=%v", grants, err)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	var count int64
	if err := db.Table("registry.workloads").Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("rollback count=%d error=%v", count, err)
	}
}
