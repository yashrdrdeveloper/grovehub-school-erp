package query

const CurrentVersion = `SELECT COALESCE(max(version), 0) FROM identity.approval_policies WHERE tenant_id = ? AND request_type = ?`
const Deactivate = `UPDATE identity.approval_policies SET active = false WHERE tenant_id = ? AND request_type = ? AND active`
const Create = `INSERT INTO identity.approval_policies(policy_id, tenant_id, request_type, version, active, created_by)
VALUES (?, ?, ?, ?, true, ?)`
