# PostgreSQL infrastructure

The initial target is a private PostgreSQL 17 writer endpoint. Start with one independently hosted database node, durable storage, scoped roles, monitoring, and proven backup/restore. This does not provide host-level high availability.

The optional high-availability layout may add separate database nodes, Patroni, etcd quorum, fencing, and role-aware gateways. Keep the existing application URL writer-only. Decide synchronous/asynchronous replication and RPO/RTO before deployment. Never treat failover as a guarantee that in-flight application transactions succeed.

The local development Compose definition is under `topology/single-node/`. It binds to loopback and is not production-ready. No production database configuration or credentials are included.

