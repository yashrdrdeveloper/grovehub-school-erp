package constants

// SnapshotQuery reads a single account, its tenant-scoped assignments, registered
// permissions and the corresponding tenant entitlements in one SQL statement.
const SnapshotQuery = `SELECT
    a.account_id::text AS account_id,
    a.tenant_id AS tenant_id,
    a.status AS account_status,
    r.role_id::text AS role_id,
    r.tenant_id AS role_tenant_id,
    r.status AS role_status,
    p.code AS permission_code,
    p.project_id::text AS permission_project_id,
    (p.active AND (
        (p.project_id IS NULL AND p.module = 'IDENTITY' AND
            (p.feature_id IS NULL OR (f.project_id IS NULL AND f.module = 'IDENTITY')))
        OR (p.project_id = CAST(NULLIF(?, '') AS uuid) AND f.project_id = p.project_id AND f.module = p.module)
    )) AS permission_active,
    f.code AS feature_code,
    f.active AS feature_active,
    tf.enabled AS feature_enabled
FROM identity.accounts a
LEFT JOIN identity.account_roles ar ON ar.tenant_id = a.tenant_id AND ar.account_id = a.account_id
LEFT JOIN identity.roles r ON r.tenant_id = ar.tenant_id AND r.role_id = ar.role_id
LEFT JOIN identity.role_permissions rp ON rp.tenant_id = r.tenant_id AND rp.role_id = r.role_id
LEFT JOIN identity.permissions p ON p.permission_id = rp.permission_id
LEFT JOIN identity.features f ON f.feature_id = p.feature_id
LEFT JOIN identity.tenant_features tf ON tf.tenant_id = a.tenant_id AND tf.feature_id = f.feature_id
WHERE a.tenant_id = ? AND a.account_id = ?
ORDER BY r.role_id, p.code`
