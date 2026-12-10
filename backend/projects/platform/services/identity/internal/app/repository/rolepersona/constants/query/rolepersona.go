package query

const Insert = `INSERT INTO identity.role_personas (tenant_id, role_id, persona_code)
VALUES (?, ?, ?)`

const DeleteForRole = `DELETE FROM identity.role_personas WHERE tenant_id = ? AND role_id = ?`
