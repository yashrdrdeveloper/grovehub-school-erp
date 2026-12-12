package query

// Global authority must be acquired before any tenant authority lock.
// Shared locks permit independent tenants to proceed concurrently.
const LockGlobalShared = `SELECT pg_advisory_xact_lock_shared(hashtextextended('identity:authority:global:v1', 0))`
const LockGlobalExclusive = `SELECT pg_advisory_xact_lock(hashtextextended('identity:authority:global:v1', 0))`
