package constants

const ActiveFeature = `SELECT feature_id::text FROM identity.features
WHERE project_id = ? AND code = ? AND active`

const ActivateFeature = `UPDATE identity.features
SET active = true, version = version + 1, updated_at = now()
WHERE project_id = ? AND code = ? AND NOT active`

const ActivePermission = `SELECT p.permission_id::text FROM identity.permissions p
JOIN identity.features f ON f.feature_id = p.feature_id AND f.project_id = p.project_id AND f.module = p.module
WHERE p.project_id = ? AND p.code = ? AND p.active AND f.active`

const ActivatePermission = `UPDATE identity.permissions p
SET active = true, version = p.version + 1, updated_at = now()
FROM identity.features f
WHERE p.project_id = ? AND p.code = ? AND NOT p.active
AND f.feature_id = p.feature_id AND f.project_id = p.project_id AND f.module = p.module AND f.active`

const SetEntitlement = `INSERT INTO identity.tenant_features (tenant_id, feature_id, enabled)
VALUES (?, ?, ?)
ON CONFLICT (tenant_id, feature_id) DO UPDATE
SET enabled = EXCLUDED.enabled, version = identity.tenant_features.version + 1, updated_at = now()
WHERE identity.tenant_features.enabled IS DISTINCT FROM EXCLUDED.enabled`
