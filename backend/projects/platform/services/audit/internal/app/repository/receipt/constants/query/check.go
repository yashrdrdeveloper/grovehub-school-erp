package query

const (
	CheckStorage = "SELECT project_id,tenant_id,execution_id,workload_id,resource_type,resource_id,operation,previous_version,correlation_id,occurred_at FROM audit.mutation_receipts LIMIT 0"
)
