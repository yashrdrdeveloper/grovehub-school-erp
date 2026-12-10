package query

const Delete = `DELETE FROM identity.role_permissions WHERE tenant_id = ? AND role_id = ?`
const Insert = `INSERT INTO identity.role_permissions (tenant_id, role_id, permission_id, granted_by)
VALUES (?, ?, ?, ?)`
const Exists = `SELECT EXISTS (SELECT 1 FROM identity.role_permissions WHERE tenant_id = ? AND permission_id = ?)`
