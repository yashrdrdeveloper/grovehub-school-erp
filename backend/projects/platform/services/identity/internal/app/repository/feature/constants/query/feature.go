package query

const Insert = `INSERT INTO identity.features (feature_id, code, module, name, active)
VALUES (?, ?, ?, ?, false) ON CONFLICT (code) DO NOTHING`

const GetByCode = `SELECT feature_id::text AS feature_id, code, module, name, active
FROM identity.features WHERE code = ? AND project_id IS NULL FOR SHARE`

const ActivateByCode = `UPDATE identity.features SET active = true, version = version + 1, updated_at = now()
WHERE code = ? AND project_id IS NULL AND NOT active`

const InsertForProject = `INSERT INTO identity.features (feature_id, code, module, name, active, project_id)
VALUES (?, ?, ?, ?, false, ?) ON CONFLICT (code) DO NOTHING`

const GetByCodeForProject = `SELECT feature_id::text AS feature_id, code, module, name, active, project_id::text AS project_id
FROM identity.features WHERE code = ? AND project_id = ? FOR SHARE`

const ActiveForProject = `SELECT feature_id::text FROM identity.features WHERE project_id = ? AND code = ? AND active`

const ActivateForProject = `UPDATE identity.features SET active = true, version = version + 1, updated_at = now()
WHERE project_id = ? AND code = ? AND NOT active`
