package constants

const (
	ActivityQuery = "SELECT project_id, subject_account_id, occurrence_id FROM audit.activities LIMIT 0"
	RejectionQuery = "SELECT fingerprint FROM audit.rejected_events LIMIT 0"
	ReceiptQuery = "SELECT project_id, tenant_id, source_event_id FROM audit.event_receipts LIMIT 0"
	ProjectActivityQuery = "SELECT project_id,event_id,workload_id,actor_id,resource_id,operation,occurred_at,correlation_id FROM audit.project_activities LIMIT 0"
	MutationReceiptQuery = "SELECT project_id,tenant_id,execution_id,workload_id,resource_type,resource_id,operation,previous_version,correlation_id,occurred_at FROM audit.mutation_receipts LIMIT 0"
)
