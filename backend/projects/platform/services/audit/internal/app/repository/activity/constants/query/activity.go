package query

const (
	FindIdentity        = "project_id = ? AND (audit_id = ? OR source_event_id = ?)"
	ActivitySearchTable = "audit.activities AS a"
	TenantScope         = "a.project_id = ? AND a.tenant_id = ?"
	SelfScope           = "((a.asset_type = 'ACCOUNT' AND a.asset_id = ?) OR (a.asset_type = 'INVITATION' AND a.subject_account_id = ?))"
)
