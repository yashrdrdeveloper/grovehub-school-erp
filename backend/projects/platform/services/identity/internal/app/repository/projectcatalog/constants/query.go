package constants

const InsertFeature = `INSERT INTO identity.features (feature_id, code, module, name, active, project_id)
VALUES (?, ?, ?, ?, false, ?) ON CONFLICT (code) DO NOTHING`

const FindFeature = `SELECT feature_id::text AS id, module, name
FROM identity.features WHERE code = ? AND project_id = ? FOR SHARE`

const InsertPermission = `INSERT INTO identity.permissions (permission_id, code, module, name, feature_id, active, project_id)
VALUES (?, ?, ?, ?, ?, false, ?) ON CONFLICT (code) DO NOTHING`

const FindPermission = `SELECT permission_id::text AS id, module, name, feature_id::text AS feature_id
FROM identity.permissions WHERE code = ? AND project_id = ? FOR SHARE`
