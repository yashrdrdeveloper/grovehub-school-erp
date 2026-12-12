package query

const Create = `INSERT INTO identity.approval_policy_steps (tenant_id, policy_id, step_number, required_permission_code, required_role_id)
VALUES (?, ?, ?, ?, ?)`

const ListByPolicy = `SELECT tenant_id, policy_id::text AS policy_id, step_number, required_permission_code, required_role_id::text AS required_role_id FROM identity.approval_policy_steps WHERE tenant_id = ? AND policy_id = ? ORDER BY step_number`
