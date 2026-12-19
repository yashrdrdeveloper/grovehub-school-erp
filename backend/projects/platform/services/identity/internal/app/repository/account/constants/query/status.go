package query

const ChangeStatus = `UPDATE identity.account_memberships m
SET status = ?, version = m.version + 1, updated_at = ?
WHERE m.tenant_id = ? AND m.account_id = ? AND m.status = ?
AND EXISTS (SELECT 1 FROM identity.accounts a WHERE a.account_id = m.account_id AND a.version = ?)`

const ActivateAccountSetup = `UPDATE identity.accounts
SET status = 'ACTIVE', version = version + 1, updated_at = ?
WHERE account_id = ? AND version = ? AND status = 'PENDING_SETUP'`

const ActivateMembershipSetup = `UPDATE identity.account_memberships
SET status = 'ACTIVE', version = version + 1, updated_at = ?
WHERE tenant_id = ? AND account_id = ? AND status = 'PENDING_SETUP'`
