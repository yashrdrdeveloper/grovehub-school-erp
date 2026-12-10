package query

const LockAccount = `SELECT account_id::text AS account_id FROM identity.accounts
WHERE tenant_id = ? AND account_id = ? FOR UPDATE`

const LockCandidates = `SELECT role_id::text AS role_id FROM identity.roles
WHERE tenant_id = ? AND role_id::text IN ? ORDER BY role_id FOR SHARE`

const DeleteAssignments = `DELETE FROM identity.account_roles WHERE tenant_id = ? AND account_id = ?`

const InsertAssignment = `INSERT INTO identity.account_roles
(tenant_id, account_id, role_id, assignment_type, granted_by) VALUES (?, ?, ?, ?, ?)`

const CountByTenant = `SELECT count(*) FROM identity.account_roles WHERE tenant_id = ?`

const CountForAccount = `SELECT count(*) FILTER (WHERE assignment_type = 'PRIMARY') AS primary_count,
count(*) FILTER (WHERE assignment_type = 'SECONDARY') AS secondary_count
FROM identity.account_roles WHERE tenant_id = ? AND account_id = ?`

const CountForRole = `SELECT count(*) FROM identity.account_roles WHERE tenant_id = ? AND role_id = ?`

const InsertSecondaryAssignment = `INSERT INTO identity.account_roles
(tenant_id, account_id, role_id, assignment_type, granted_by) VALUES (?, ?, ?, 'SECONDARY', ?)`

const InsertPrimaryAssignment = `INSERT INTO identity.account_roles
(tenant_id, account_id, role_id, assignment_type, granted_by) VALUES (?, ?, ?, 'PRIMARY', ?)`
