package query

const (
	EventReceiptTable   = "audit.event_receipts"
	EventReceiptColumns = "audit_id, tenant_id"
	FindEventReceipt    = "project_id = ? AND source_event_id = ?"
	InsertEventReceipt  = "INSERT INTO audit.event_receipts(project_id,tenant_id,source_event_id,audit_id) VALUES (?,?,?,?) ON CONFLICT (project_id,source_event_id) DO NOTHING"
)
