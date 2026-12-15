package initialization_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"testing"
	"time"

	"gorm.io/gorm"

	administrator "grovehub/services/registry/internal/app/strategies/command/bootstrapadmin/initialization"
)

func TestInitializeRejectsMissingDependencies(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name string
		ctx  context.Context
		db   *gorm.DB
	}{
		{"missing database", context.Background(), nil},
		{"missing context", nil, &gorm.DB{}},
		{"canceled context", ctx, &gorm.DB{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			id, err := administrator.Initialize(test.ctx, test.db, administrator.Input{})
			if err == nil || id != "" {
				t.Fatal("invalid dependencies accepted")
			}
		})
	}
}

func TestInitializeRejectsInvalidInputBeforeDatabaseAccess(t *testing.T) {
	now := time.Now().UTC()
	publicKey, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	valid := administrator.Input{
		Issuer:     "operator",
		Subject:    "initial-administrator",
		KeyID:      "operator-key",
		PublicKey:  base64.RawURLEncoding.EncodeToString(publicKey),
		ValidFrom:  now.Add(-time.Minute),
		ValidUntil: now.Add(time.Hour),
	}

	tests := []struct {
		name   string
		change func(*administrator.Input)
	}{
		{"invalid issuer", func(i *administrator.Input) { i.Issuer = "" }},
		{"invalid subject", func(i *administrator.Input) { i.Subject = "invalid subject" }},
		{"invalid key ID", func(i *administrator.Input) { i.KeyID = "key.with.dots" }},
		{"invalid public key", func(i *administrator.Input) { i.PublicKey = "bad" }},
		{"expired key", func(i *administrator.Input) { i.ValidUntil = now.Add(-time.Second) }},
		{"future key", func(i *administrator.Input) { i.ValidFrom = now.Add(time.Minute) }},
		{"unbounded lifetime", func(i *administrator.Input) { i.ValidUntil = now.Add(367 * 24 * time.Hour) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := valid
			test.change(&input)
			// A zero-value DB intentionally cannot execute SQL: each invalid
			// input must be rejected before attempting any database operation.
			id, err := administrator.Initialize(context.Background(), &gorm.DB{}, input)
			if err == nil || id != "" {
				t.Fatal("invalid input accepted")
			}
		})
	}
}
