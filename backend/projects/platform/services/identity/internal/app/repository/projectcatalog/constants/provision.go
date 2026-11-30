package constants

const LockAdministrator = `SELECT version FROM identity.accounts
WHERE tenant_id = ? AND account_id = ? AND status = 'ACTIVE' FOR UPDATE`

const AssignmentCounts = `SELECT count(*) FILTER (WHERE assignment_type = 'PRIMARY') AS primary_count,
count(*) FILTER (WHERE assignment_type = 'SECONDARY') AS secondary_count
FROM identity.account_roles WHERE tenant_id = ? AND account_id = ?`

const ExistingGrant = `SELECT EXISTS (SELECT 1 FROM identity.role_permissions
WHERE tenant_id = ? AND permission_id = ?)`

const InsertProvisionRole = `INSERT INTO identity.roles
(role_id, tenant_id, name, normalized_name, description, status, search_details)
VALUES (?, ?, ?, ?, 'Initial project permission delegation', 'ACTIVE', ?)`

const InsertProvisionPersona = `INSERT INTO identity.role_personas (tenant_id, role_id, persona_code)
VALUES (?, ?, 'PROJECT_PERMISSION_ADMIN')`

const InsertProvisionGrant = `INSERT INTO identity.role_permissions (tenant_id, role_id, permission_id)
VALUES (?, ?, ?)`

const InsertProvisionAssignment = `INSERT INTO identity.account_roles
(tenant_id, account_id, role_id, assignment_type) VALUES (?, ?, ?, 'SECONDARY')`

const InsertProvisionReceipt = `INSERT INTO identity.project_permission_provision_receipts
(tenant_id, project_id, permission_id, account_id, role_id, workload_id, account_version, tenant_generation)
VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (tenant_id, permission_id) DO NOTHING`

const AdvanceProvisionAccount = `UPDATE identity.accounts SET version = version + 1, updated_at = now()
WHERE tenant_id = ? AND account_id = ? AND version = ? AND status = 'ACTIVE'`
