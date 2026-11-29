package constants

const Insert = `INSERT INTO audit.project_activities(project_id,event_id,workload_id,actor_id,resource_id,operation,occurred_at,correlation_id)
VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(project_id,event_id) DO NOTHING`

const Identical = `SELECT EXISTS(SELECT 1 FROM audit.project_activities
WHERE project_id=? AND event_id=? AND workload_id=? AND actor_id=? AND resource_id=?
AND operation=? AND occurred_at=? AND correlation_id IS NOT DISTINCT FROM CAST(? AS uuid))`

const Search = `SELECT project_id,event_id,workload_id,actor_id,resource_id,operation,occurred_at,correlation_id
FROM audit.project_activities WHERE project_id=? ORDER BY occurred_at DESC,event_id DESC LIMIT ? OFFSET ?`
