package query

const Create = `INSERT INTO identity.approval_policy_steps (tenant_id, policy_id, step_number, required_permission_code, required_role_id)
VALUES (?, ?, ?, ?, ?)`
