# Deployment sequence

## Stage 0: verify the target release

- Record commit and artifact digest.
- Confirm actual listener addresses, health routes, frontend proxy behavior, URL environment names, migrations, and network exposure from the release being deployed.
- Resolve the current documentation/configuration port differences before writing Coolify service targets.

## Stage 1: local and staging database endpoint

- Start the loopback-only local Compose database for development, or provision an approved private staging host.
- Configure scoped application and migration roles separately.
- Test the unchanged application build with the appropriate existing URL environment name.
- Test TLS and wrong-certificate rejection for remote endpoints.

## Stage 2: backup and recovery readiness

- Configure WAL-G to write to a mounted VPS backup directory using `databases/postgresql/backups/wal-g/wal-g.env.example` as the setting template. If an S3-compatible service is later selected, use the optional `.s3` template and its own credentials.
- Verify a backup and isolated restore before relying on the database for staging data.
- Alert on backup age, WAL archive failure, storage headroom, and restore-chain issues. Same-VPS backups do not cover VPS or disk loss.

## Stage 3: Coolify staging

- Deploy the existing application artifacts independently.
- Inject URLs and workload credentials as runtime secrets.
- Run existing migrations as controlled one-off operations.
- Verify private networking, health checks, route exposure, and frontend proxy/auth behavior.

## Stage 4: optional HA and production

- Decide provider, failure domains, durability mode, RPO/RTO, data residency, retention, and budget.
- Test failover, fencing, application reconnect behavior, and recovery.
- Promote only after approved data migration, release, and rollback runbooks are rehearsed.

## Separately gated work

- Database trigger audit schema and archival.
- Transparent read replica query routing.
- Production deployment or paid infrastructure provisioning.

