package query

const AvailableForTenant = `SELECT p.code, p.name, COALESCE(f.code, '') AS feature,
COALESCE(p.project_id::text, '') AS project_id
FROM identity.permissions p
LEFT JOIN identity.features f ON f.feature_id = p.feature_id
LEFT JOIN identity.tenant_features tf ON tf.feature_id = f.feature_id AND tf.tenant_id = ?
WHERE p.active AND (
    (p.project_id IS NULL AND p.module = 'IDENTITY' AND
        (p.feature_id IS NULL OR (f.project_id IS NULL AND f.module = 'IDENTITY' AND f.active AND tf.enabled)))
    OR (p.project_id = CAST(NULLIF(?, '') AS uuid) AND f.project_id = p.project_id
        AND f.module = p.module AND f.active AND tf.enabled)
)
ORDER BY p.code`
