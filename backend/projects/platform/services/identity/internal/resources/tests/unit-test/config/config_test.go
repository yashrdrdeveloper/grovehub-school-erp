package config_test

import (
	"testing"

	config "grovehub/services/identity/internal/app/config/impl"
)

func TestRBACModeConfig(t *testing.T) {
	t.Setenv("IDENTITY_RBAC_MODE", "strict")
	t.Setenv("IDENTITY_ALLOWED_ORIGIN", "")
	if _, err := config.Load(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IDENTITY_RBAC_MODE", "legacy-development")
	t.Setenv("OTEL_DEPLOYMENT_ENVIRONMENT", "development")
	t.Setenv("IDENTITY_ALLOWED_ORIGIN", "https://school.example")
	if _, err := config.Load(); err == nil {
		t.Fatal("public legacy origin must be rejected")
	}
	t.Setenv("IDENTITY_ALLOWED_ORIGIN", "http://127.0.0.1:4173")
	if _, err := config.Load(); err != nil {
		t.Fatalf("explicit local development must be supported: %v", err)
	}
	t.Setenv("OTEL_DEPLOYMENT_ENVIRONMENT", "production")
	if _, err := config.Load(); err == nil {
		t.Fatal("production legacy mode must be rejected")
	}
}
