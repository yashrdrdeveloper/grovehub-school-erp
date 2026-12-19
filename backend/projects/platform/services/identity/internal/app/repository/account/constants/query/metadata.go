package query

const UpdateMetadata = `UPDATE identity.accounts a
SET username = ?, search_details = ?, version = version + 1, updated_at = ?
WHERE account_id = ? AND version = ? AND status IN ('ACTIVE','PENDING_SETUP')
AND EXISTS (SELECT 1 FROM identity.account_memberships m WHERE m.tenant_id = ? AND m.account_id = a.account_id AND m.status = ?)`
