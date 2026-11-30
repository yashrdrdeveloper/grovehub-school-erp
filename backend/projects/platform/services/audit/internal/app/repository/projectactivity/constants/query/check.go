package query

const (
	CheckStorage = "SELECT project_id,event_id,workload_id,actor_id,resource_id,operation,occurred_at,correlation_id FROM audit.project_activities LIMIT 0"
)
