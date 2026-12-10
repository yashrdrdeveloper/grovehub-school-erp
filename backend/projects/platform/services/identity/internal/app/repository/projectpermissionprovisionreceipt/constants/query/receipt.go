package query

const Create = `INSERT INTO identity.project_permission_provision_receipts
(tenant_id, project_id, permission_id, account_id, role_id, workload_id, account_version, tenant_generation)
VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (tenant_id, permission_id) DO NOTHING`
