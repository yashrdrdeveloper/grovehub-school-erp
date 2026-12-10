package query

const Insert = `INSERT INTO identity.approval_decisions
(tenant_id, request_id, requester_id, step_number, reviewer_id, decision, comment, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
