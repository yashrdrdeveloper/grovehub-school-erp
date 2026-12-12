package query

const Create = `INSERT INTO identity.tenant_rbac_provision_receipts (receipt_id, tenant_id, operator_id, input_sha256, result)
VALUES (?, ?, ?, ?, CAST(? AS jsonb))`

const ExistsByTenant = `SELECT EXISTS (SELECT 1 FROM identity.tenant_rbac_provision_receipts WHERE tenant_id = ?)`

const TenantIDs = `SELECT DISTINCT tenant_id FROM identity.tenant_rbac_provision_receipts ORDER BY tenant_id`
