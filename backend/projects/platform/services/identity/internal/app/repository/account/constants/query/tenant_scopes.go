package query

const TenantIDs = `SELECT DISTINCT tenant_id FROM identity.accounts WHERE tenant_id IS NOT NULL AND btrim(tenant_id) <> '' ORDER BY tenant_id`
