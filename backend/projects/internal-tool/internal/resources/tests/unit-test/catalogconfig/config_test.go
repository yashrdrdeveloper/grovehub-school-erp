package catalogconfig_test

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/catalogconfig"
)

const projectID = "11111111-1111-4111-8111-111111111111"
const templateID = "22222222-2222-4222-8222-222222222222"

func TestGenerate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "catalog")
	if err := catalogconfig.Generate(dir, projectID, "dev", templateID); err != nil {
		t.Fatal(err)
	}
	envPath, sqlPath := filepath.Join(dir, "internal-tool.env"), filepath.Join(dir, "catalog-grants.sql")
	env, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	sql, err := os.ReadFile(sqlPath)
	if err != nil {
		t.Fatal(err)
	}

	values := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(env)), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok || values[key] != "" {
			t.Fatal("invalid environment file")
		}
		values[key] = value
	}
	if len(values) != 5 || values["INTERNAL_TOOL_CATALOG_ENVIRONMENT"] != "dev" ||
		values["INTERNAL_TOOL_CATALOG_TEMPLATE_ID"] != templateID ||
		values["INTERNAL_TOOL_PLATFORM_ORIGIN"] != "http://127.0.0.1:8080" ||
		values["INTERNAL_TOOL_WORKLOAD_KEY_ID"] != "internal-tool-catalog-dev" {
		t.Fatal("unexpected catalog binding")
	}
	secret := values["INTERNAL_TOOL_WORKLOAD_PRIVATE_KEY"]
	private, err := base64.RawURLEncoding.Strict().DecodeString(secret)
	if err != nil || len(private) != ed25519.PrivateKeySize {
		t.Fatal("invalid generated key")
	}
	public := ed25519.PrivateKey(private).Public().(ed25519.PublicKey)
	grant := string(sql)
	if !strings.Contains(grant, hex.EncodeToString(public)) ||
		!strings.Contains(grant, "'PLATFORM','internal.integration.catalog.read',false") ||
		!strings.Contains(grant, "'PLATFORM','internal.platform.service-configuration.read',false") ||
		strings.Count(grant, "INSERT INTO registry.workload_grants") != 2 ||
		!strings.Contains(grant, "project_id='"+projectID+"' AND status='ACTIVE'") ||
		!strings.Contains(grant, "'internal-tool','internal-tool','ACTIVE'") ||
		!strings.Contains(grant, "interval '30 days'") ||
		strings.Contains(grant, secret) || strings.Contains(grant, hex.EncodeToString(private)) ||
		strings.Contains(grant, "target_tenant_id") || strings.Contains(grant, "target_project_id") ||
		!strings.HasPrefix(grant, "BEGIN;") || !strings.HasSuffix(grant, "COMMIT;\n") {
		t.Fatal("incorrect or overbroad Registry provisioning")
	}
	if runtime.GOOS != "windows" {
		for path, mode := range map[string]os.FileMode{dir: 0700, envPath: 0600, sqlPath: 0600} {
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm() != mode {
				t.Fatal("unsafe permissions", path, err)
			}
		}
	}
	if err := catalogconfig.Generate(dir, projectID, "dev", templateID); err == nil {
		t.Fatal("existing directory overwritten")
	}
	after, err := os.ReadFile(envPath)
	if err != nil || string(after) != string(env) {
		t.Fatal("existing credentials changed", err)
	}
}

func TestInvalidInputs(t *testing.T) {
	for _, tc := range [][3]string{
		{"invalid", "dev", templateID},
		{"00000000-0000-0000-0000-000000000000", "dev", templateID},
		{projectID, "dev;echo bad", templateID},
		{projectID, "d", templateID},
		{projectID, "dev", "invalid"},
		{projectID, "dev", "00000000-0000-0000-0000-000000000000"},
	} {
		dir := filepath.Join(t.TempDir(), "catalog")
		if err := catalogconfig.Generate(dir, tc[0], tc[1], tc[2]); err == nil {
			t.Fatal("invalid binding accepted")
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatal("directory created for invalid input", err)
		}
	}
}
