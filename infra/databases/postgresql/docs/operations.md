# PostgreSQL operations

Before a host is used for staging or production, define storage capacity, disk alerts, connection budgets, maintenance windows, scoped roles, TLS, backup frequency, WAL retention, retention ownership, and tested recovery time.

Keep application runtime logins separate from migration/admin logins. Revoke unintended `CONNECT` privileges and verify role membership and database ownership on the server; environment isolation alone does not enforce PostgreSQL authorization.

For HA, monitor primary role, replication health/lag, quorum, fencing, WAL growth, slots, and gateway health. Never remove WAL required by an unverified backup chain to recover disk space.

