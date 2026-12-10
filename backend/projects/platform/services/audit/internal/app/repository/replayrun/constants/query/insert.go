package query

const Insert = "INSERT INTO audit.replay_runs(replay_id,project_id,tenant_id,source_event_id,audit_id,operator_label) VALUES (?,?,?,?,?,?)"
