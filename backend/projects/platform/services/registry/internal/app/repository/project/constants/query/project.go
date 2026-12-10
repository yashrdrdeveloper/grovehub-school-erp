package query

const FindByID = "project_id = ?"

const ChangeStatus = `UPDATE registry.projects SET status = ?, version = version + 1, updated_at = now()
WHERE project_id = ? AND version = ? AND status <> ? RETURNING *`
