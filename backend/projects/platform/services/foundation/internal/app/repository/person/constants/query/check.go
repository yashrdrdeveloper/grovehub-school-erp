package query

const CheckStorage = "SELECT gid, first_name, middle_name, last_name, status, version, search_details, create_idempotency_key, create_request_hash, created_at, updated_at FROM foundation.persons LIMIT 0"
