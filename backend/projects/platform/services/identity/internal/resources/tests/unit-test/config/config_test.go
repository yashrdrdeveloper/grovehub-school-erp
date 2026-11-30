package config_test

import (
	"testing"

	config "grovehub/services/identity/internal/app/config/impl"
)

func TestStrictRBACInEveryEnvironment(t *testing.T) {
	for _, environment := range []string{"development", "production"} {
		t.Setenv("OTEL_DEPLOYMENT_ENVIRONMENT", environment)
		t.Setenv("IDENTITY_ALLOWED_ORIGIN", "http://127.0.0.1:4173")
		for _, mode := range []string{"", "strict", "legacy-development", "unknown"} {
			t.Setenv("IDENTITY_RBAC_MODE", mode)
			_, err := config.Load()
			if (err == nil) != (mode == "" || mode == "strict") {
				t.Fatalf("%s/%s: unexpected result %v", environment, mode, err)
			}
		}
	}
}
