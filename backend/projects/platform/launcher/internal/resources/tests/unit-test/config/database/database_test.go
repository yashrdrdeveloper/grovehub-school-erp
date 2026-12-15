package database_test

import (
	"testing"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	databaseconfig "grovehub/launcher/internal/src/config/database"
)

func TestRuntimeDatabaseConfigurationIsRequiredAndBounded(t *testing.T) {
	t.Setenv("REGISTRY_DATABASE_URL", "postgres://runtime")
	t.Setenv("REGISTRY_DB_MAX_OPEN", "101")
	if _, err := databaseconfig.RuntimeFromEnv("registry"); err == nil {
		t.Fatal("invalid pool limit accepted")
	}
	t.Setenv("REGISTRY_DB_MAX_OPEN", "")
	t.Setenv("REGISTRY_DATABASE_URL", "")
	if _, err := databaseconfig.RuntimeFromEnv("registry"); err == nil {
		t.Fatal("missing runtime URL accepted")
	}
}

func TestOperatorDatabaseConfigurationDoesNotReadUnrelatedSettings(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://operator")
	t.Setenv("AUDIT_DATABASE_URL", "")
	t.Setenv("AUDIT_DB_MAX_OPEN", "invalid")
	if _, err := databaseconfig.BusinessFromEnv(); err != nil {
		t.Fatalf("business config read Audit pool: %v", err)
	}
	if settings, err := databaseconfig.AuditFromEnv(true); err != nil || settings.URL != "" {
		t.Fatalf("shared Audit config=%+v err=%v", settings, err)
	}
	t.Setenv("AUDIT_DB_MAX_OPEN", "")
	if settings, err := databaseconfig.AuditFromEnv(false); err != nil || settings.URL != "postgres://operator" || settings.MaxOpen != bootstrapconstants.AuditPoolMaxOpen || settings.MaxIdle != bootstrapconstants.AuditPoolMaxIdle {
		t.Fatalf("Audit fallback config=%+v err=%v", settings, err)
	}
}

func TestRuntimeConfigurationSetValidatesBeforeReturningAnySettings(t *testing.T) {
	t.Setenv("REGISTRY_DATABASE_URL", "postgres://registry")
	if settings, err := databaseconfig.RuntimeSetFromEnv([]string{"registry", "identity"}); err == nil || settings != nil {
		t.Fatalf("incomplete runtime set=%v err=%v", settings, err)
	}
}

func TestAuditOperatorDatabaseConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name, auditURL, databaseURL, maxOpen, maxIdle string
		shared                                        bool
		wantURL                                       string
		wantMaxOpen, wantMaxIdle                      int
		wantErr                                       bool
	}{
		{name: "explicit URL with shared pool available", auditURL: "postgres://audit", databaseURL: "postgres://business", shared: true, wantURL: "postgres://audit", wantMaxOpen: bootstrapconstants.AuditPoolMaxOpen, wantMaxIdle: bootstrapconstants.AuditPoolMaxIdle},
		{name: "explicit URL without shared pool and overrides", auditURL: "postgres://audit", maxOpen: "7", maxIdle: "3", wantURL: "postgres://audit", wantMaxOpen: 7, wantMaxIdle: 3},
		{name: "missing audit URL reuses shared pool", databaseURL: "postgres://business", shared: true},
		{name: "business URL fallback uses audit defaults", databaseURL: "postgres://business", wantURL: "postgres://business", wantMaxOpen: bootstrapconstants.AuditPoolMaxOpen, wantMaxIdle: bootstrapconstants.AuditPoolMaxIdle},
		{name: "business URL fallback uses audit overrides", databaseURL: "postgres://business", maxOpen: "8", maxIdle: "4", wantURL: "postgres://business", wantMaxOpen: 8, wantMaxIdle: 4},
		{name: "missing URLs without shared pool", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("AUDIT_DATABASE_URL", tc.auditURL)
			t.Setenv("DATABASE_URL", tc.databaseURL)
			t.Setenv("AUDIT_DB_MAX_OPEN", tc.maxOpen)
			t.Setenv("AUDIT_DB_MAX_IDLE", tc.maxIdle)
			got, err := databaseconfig.AuditFromEnv(tc.shared)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("configuration=%+v, want an error", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.URL != tc.wantURL || got.MaxOpen != tc.wantMaxOpen || got.MaxIdle != tc.wantMaxIdle {
				t.Fatalf("configuration=%+v, want URL=%q open=%d idle=%d", got, tc.wantURL, tc.wantMaxOpen, tc.wantMaxIdle)
			}
		})
	}
}
