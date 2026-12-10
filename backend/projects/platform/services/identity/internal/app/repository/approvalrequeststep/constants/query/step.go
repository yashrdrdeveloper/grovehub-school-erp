package query

const Insert = `INSERT INTO identity.approval_request_steps (tenant_id, request_id, step_number, required_permission_code, required_role_id)
VALUES (?, ?, ?, ?, ?)`
