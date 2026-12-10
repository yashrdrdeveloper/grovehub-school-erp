package query

const Set = `INSERT INTO identity.tenant_features (tenant_id, feature_id, enabled)
VALUES (?, ?, ?) ON CONFLICT (tenant_id, feature_id) DO UPDATE
SET enabled = EXCLUDED.enabled, version = identity.tenant_features.version + 1, updated_at = now()
WHERE identity.tenant_features.enabled IS DISTINCT FROM EXCLUDED.enabled`

const IsEnabled = `SELECT count(*) FROM identity.features f
JOIN identity.tenant_features tf ON tf.feature_id = f.feature_id
WHERE tf.tenant_id = ? AND f.code = ? AND f.active AND tf.enabled`
