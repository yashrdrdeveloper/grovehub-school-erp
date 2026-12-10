package query

const Create = `INSERT INTO identity.approval_policy_receipts (receipt_id, tenant_id, operator_id, author_id, input_sha256, result)
VALUES (?, ?, ?, ?, ?, CAST(? AS jsonb))`
