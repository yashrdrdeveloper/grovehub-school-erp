package query

const CheckStorage = "SELECT person_gid, type, value, normalized_value, is_primary, is_verified, created_at, updated_at FROM foundation.person_contacts LIMIT 0"
