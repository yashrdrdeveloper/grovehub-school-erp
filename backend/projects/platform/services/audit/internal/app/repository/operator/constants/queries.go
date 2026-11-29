package constants

const (
	InsertActivity = "INSERT INTO audit.operator_activities(event_id,source,actor_id,resource_id,operation,occurred_at,correlation_id) VALUES(?,'internal-tool',?,?,?,?,?) ON CONFLICT(event_id) DO NOTHING"
	IdenticalActivity = "SELECT EXISTS(SELECT 1 FROM audit.operator_activities WHERE event_id=? AND source='internal-tool' AND actor_id=? AND resource_id=? AND operation=? AND occurred_at=? AND correlation_id IS NOT DISTINCT FROM CAST(? AS uuid))"
	SearchActivities = "SELECT event_id,actor_id,resource_id,operation,occurred_at,correlation_id FROM audit.operator_activities ORDER BY occurred_at DESC,event_id DESC LIMIT ? OFFSET ?"
)
