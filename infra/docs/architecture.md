# Infrastructure architecture

```text
Coolify
  ├── Platform backend ──────────┐
  ├── School backend/frontend    │ existing application contracts
  ├── Internal Tool backend/FE   │
  └── infrastructure resources  │
                                 ▼
                         private PostgreSQL writer endpoint
                         ├── self-hosted PostgreSQL
                         └── compatible managed PostgreSQL

Platform backend ── existing NATS URL ──> NATS
PostgreSQL WAL-G ──> mounted VPS backup directory (initial option)
                  └──> optional S3-compatible endpoint (e.g. self-hosted MinIO)
Monitoring ── private network ──> PostgreSQL, NATS and application probes
```

Coolify is the deployment platform, not the owner of database semantics. PostgreSQL, NATS, backup storage, and monitoring remain independently managed resources. The application services keep their existing environment contracts and do not call Coolify or backup storage to administer infrastructure.

## Database boundary

Applications connect directly to a PostgreSQL endpoint using their existing URL settings. The endpoint may be self-hosted or managed. Do not add read/write URL pairs, provider selectors, application-side routing, or a second pool as part of this infrastructure project.

The Platform launcher currently has service-specific runtime URL settings (`*_DATABASE_URL`). `DATABASE_URL` and optional `AUDIT_DATABASE_URL` also participate in existing operator/migration paths. School and Internal Tool URL names are described in deployment documentation and must be confirmed against the exact release before Coolify configuration. Preserve all existing names and meanings.

Each project keeps its own database and least-privilege login. They may share a PostgreSQL server, but do not share application credentials or grant cross-project database access.

## Initial and later topology

1. **Initial:** private single-node PostgreSQL on the VPS with durable storage, TLS where traffic leaves the host, scoped roles, monitoring, and tested backup/restore to a separately mounted backup path. A path on the same VPS is not an offsite backup.
2. **Optional HA:** separate PostgreSQL hosts, Patroni, quorum, fencing, replication, and a stable writer endpoint. Keep the application URL writer-only.
3. **Managed alternative:** replace each existing URL value with the compatible provider endpoint for the matching database and role. Use provider-supported pooling, backup, and HA features.

PgBouncer or HAProxy does not automatically make arbitrary application reads safe to route to replicas. No transparent query splitting is enabled by this blueprint.

