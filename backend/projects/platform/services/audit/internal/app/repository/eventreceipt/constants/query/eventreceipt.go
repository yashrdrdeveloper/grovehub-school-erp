package query

const (
	Insert = `INSERT INTO audit.event_receipts(project_id,tenant_id,source_event_id,audit_id)
VALUES (?,?,?,?) ON CONFLICT (project_id,source_event_id) DO NOTHING`
	Find  = `SELECT audit_id, tenant_id FROM audit.event_receipts WHERE project_id = ? AND source_event_id = ?`
	Check = `SELECT project_id, tenant_id, source_event_id FROM audit.event_receipts LIMIT 0`
)
