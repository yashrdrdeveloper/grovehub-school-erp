package query

const Create = `INSERT INTO identity.approval_policy_receipts (receipt_id, tenant_id, operator_id, author_id, input_sha256, result)
VALUES (?, ?, ?, ?, ?, CAST(? AS jsonb))`

const LatestByTenant = `SELECT receipt_id::text AS receipt_id, tenant_id, operator_id::text AS operator_id, author_id::text AS author_id, input_sha256, result, created_at FROM identity.approval_policy_receipts WHERE tenant_id = ? ORDER BY created_at DESC, receipt_id DESC LIMIT 1`
