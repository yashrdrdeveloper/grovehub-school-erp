// Package catalogconfig generates local development credentials without connecting
// to either project's database or granting access automatically.
package catalogconfig

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

const (
	keyID  = "internal-tool-catalog-dev"
	origin = "http://127.0.0.1:8080"
)

var (
	environmentCode = regexp.MustCompile("^[a-z][a-z0-9_-]{1,63}$")
	canonicalUUID   = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
)

func validID(value string) bool {
	return canonicalUUID.MatchString(value) && value != "00000000-0000-0000-0000-000000000000"
}

// Generate creates a new private directory and two files: a consumer-only
// environment and a one-time Registry transaction containing public material.
// Existing directories are never modified.
func Generate(dir, projectID, environment, templateID string) error {
	if !validID(projectID) || !validID(templateID) || !environmentCode.MatchString(environment) {
		return errors.New("existing Internal Tool project UUID, environment code and template UUID required")
	}

	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	env := fmt.Sprintf("INTERNAL_TOOL_CATALOG_ENVIRONMENT=%s\nINTERNAL_TOOL_CATALOG_TEMPLATE_ID=%s\nINTERNAL_TOOL_PLATFORM_ORIGIN=%s\nINTERNAL_TOOL_WORKLOAD_KEY_ID=%s\nINTERNAL_TOOL_WORKLOAD_PRIVATE_KEY=%s\n",
		environment, templateID, origin, keyID, base64.RawURLEncoding.EncodeToString(privateKey))
	sql := grantSQL(projectID, hex.EncodeToString(publicKey))

	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "internal-tool.env"), []byte(env), 0600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog-grants.sql"), []byte(sql), 0600); err != nil {
		return err
	}
	return nil
}

func grantSQL(projectID, publicHex string) string {
	return fmt.Sprintf(`BEGIN;
DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM registry.projects WHERE project_id='%s' AND status='ACTIVE') THEN
        RAISE EXCEPTION 'active Internal Tool project required';
    END IF;
END $$;

INSERT INTO registry.workloads(workload_id,project_id,issuer,subject,status)
VALUES(gen_random_uuid(),'%s','internal-tool','internal-tool','ACTIVE');

INSERT INTO registry.workload_keys(key_id,workload_id,public_key,valid_from,valid_until)
SELECT 'internal-tool-catalog-dev',workload_id,decode('%s','hex'),now(),now()+interval '30 days'
FROM registry.workloads
WHERE project_id='%s' AND issuer='internal-tool' AND subject='internal-tool';

INSERT INTO registry.workload_grants(grant_id,workload_id,scope,capability,allow_delegation)
SELECT gen_random_uuid(),workload_id,'PLATFORM','internal.integration.catalog.read',false
FROM registry.workloads
WHERE project_id='%s' AND issuer='internal-tool' AND subject='internal-tool';

INSERT INTO registry.workload_grants(grant_id,workload_id,scope,capability,allow_delegation)
SELECT gen_random_uuid(),workload_id,'PLATFORM','internal.platform.service-configuration.read',false
FROM registry.workloads
WHERE project_id='%s' AND issuer='internal-tool' AND subject='internal-tool';
COMMIT;
`, projectID, projectID, publicHex, projectID, projectID, projectID)
}
