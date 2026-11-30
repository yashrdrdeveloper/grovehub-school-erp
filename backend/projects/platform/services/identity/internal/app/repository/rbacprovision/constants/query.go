package constants

const Lock = `LOCK TABLE identity.accounts, identity.roles, identity.role_personas,
identity.role_permissions, identity.account_roles, identity.features, identity.permissions,
identity.tenant_features IN SHARE ROW EXCLUSIVE MODE`

const Existing = `SELECT EXISTS (SELECT 1 FROM identity.tenant_rbac_provision_receipts WHERE tenant_id = ?)
OR EXISTS (SELECT 1 FROM identity.account_roles WHERE tenant_id = ?)
OR EXISTS (SELECT 1 FROM identity.roles WHERE tenant_id = ?)`

const Account = `SELECT version FROM identity.accounts WHERE tenant_id = ? AND account_id = ? AND status = 'ACTIVE' FOR UPDATE`

const ActivateFeature = `UPDATE identity.features SET active = true, version = version + 1, updated_at = now()
WHERE code = ? AND project_id IS NULL AND module = 'IDENTITY' AND NOT active`

const ActivatePermission = `UPDATE identity.permissions SET active = true, version = version + 1, updated_at = now()
WHERE code = ? AND project_id IS NULL AND module = 'IDENTITY' AND NOT active`

const Entitlement = `INSERT INTO identity.tenant_features (tenant_id, feature_id, enabled)
SELECT ?, feature_id, true FROM identity.features WHERE code = ? AND project_id IS NULL AND active
ON CONFLICT (tenant_id, feature_id) DO UPDATE SET enabled = true, version = identity.tenant_features.version + 1, updated_at = now()
WHERE NOT identity.tenant_features.enabled`

const Role = `INSERT INTO identity.roles (role_id, tenant_id, name, normalized_name, status, search_details, created_by, updated_by)
VALUES (?, ?, 'Tenant administrator', 'tenant administrator', 'ACTIVE', 'tenant administrator', ?, ?)`

const Persona = `INSERT INTO identity.role_personas(tenant_id, role_id, persona_code) VALUES (?, ?, 'TENANT_ADMINISTRATOR')`
const Grant = `INSERT INTO identity.role_permissions(tenant_id, role_id, permission_id, granted_by) VALUES (?, ?, ?, ?)`
const Assignment = `INSERT INTO identity.account_roles(tenant_id, account_id, role_id, assignment_type, granted_by) VALUES (?, ?, ?, 'PRIMARY', ?)`
const Advance = `UPDATE identity.accounts SET version = version + 1, updated_at = now() WHERE tenant_id = ? AND account_id = ? AND version = ?`
const Receipt = `INSERT INTO identity.tenant_rbac_provision_receipts (receipt_id, tenant_id, operator_id, input_sha256, result)
VALUES (?, ?, ?, ?, CAST(? AS jsonb))`

const Provisioned = `SELECT EXISTS (SELECT 1 FROM identity.tenant_rbac_provision_receipts WHERE tenant_id = ?)`
