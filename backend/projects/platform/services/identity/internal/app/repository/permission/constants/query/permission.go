package query

const Insert = `INSERT INTO identity.permissions (permission_id, code, module, name, feature_id, active)
VALUES (?, ?, ?, ?, ?, false) ON CONFLICT (code) DO NOTHING`

const GetByCode = `SELECT permission_id::text AS permission_id, code, module, name, feature_id::text AS feature_id, active
FROM identity.permissions WHERE code = ? AND project_id IS NULL FOR SHARE`

const ActivateByCode = `UPDATE identity.permissions SET active = true, version = version + 1, updated_at = now()
WHERE code = ? AND project_id IS NULL AND NOT active`

const InsertForProject = `INSERT INTO identity.permissions (permission_id, code, module, name, feature_id, active, project_id)
VALUES (?, ?, ?, ?, ?, false, ?) ON CONFLICT (code) DO NOTHING`

const GetByCodeForProject = `SELECT permission_id::text AS permission_id, code, module, name, feature_id::text AS feature_id, active, project_id::text AS project_id
FROM identity.permissions WHERE code = ? AND project_id = ? FOR SHARE`

const ActiveForProject = `SELECT p.permission_id::text FROM identity.permissions p
JOIN identity.features f ON f.feature_id = p.feature_id AND f.project_id = p.project_id AND f.module = p.module
WHERE p.project_id = ? AND p.code = ? AND p.active AND f.active`

const ActivateForProject = `UPDATE identity.permissions p SET active = true, version = p.version + 1, updated_at = now()
FROM identity.features f WHERE p.project_id = ? AND p.code = ? AND NOT p.active
AND f.feature_id = p.feature_id AND f.project_id = p.project_id AND f.module = p.module AND f.active`

const FindActiveForTenant = `SELECT p.permission_id::text AS id, p.module,
COALESCE(f.code, '') AS feature_code, COALESCE(p.project_id::text, '') AS project_id
FROM identity.permissions p LEFT JOIN identity.features f ON f.feature_id = p.feature_id
WHERE p.code = ? AND p.active AND (
    (p.project_id IS NULL AND p.module = 'IDENTITY' AND
        (p.feature_id IS NULL OR (f.project_id IS NULL AND f.active AND f.module = p.module)))
    OR (p.project_id = CAST(NULLIF(?, '') AS uuid) AND f.project_id = p.project_id
        AND f.module = p.module AND f.active AND EXISTS (
            SELECT 1 FROM identity.tenant_features tf
            WHERE tf.tenant_id = ? AND tf.feature_id = f.feature_id AND tf.enabled
        ))
) FOR SHARE OF p`
