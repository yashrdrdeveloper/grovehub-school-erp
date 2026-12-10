package query

const Insert = `INSERT INTO integration.connection_tests (id, connection_id, direction, status, detail, started_at, completed_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`
const List = `connection_id = ?`
const Order = `completed_at DESC, id DESC`
