# Infrastructure verification

Future infrastructure checks belong here: TLS/connectivity, role isolation, backup/restore, replication/failover, filesystem or S3-compatible WAL archive and restore-chain verification, NATS recovery, and representative load measurements.

Use disposable data and isolated resources. Do not run destructive checks against production. The local PostgreSQL Compose resource is not evidence of production HA, backup, or restore readiness.

Run `./tests/local-postgres-backup-restore.sh` against the loopback-only local stack to validate a disposable PostgreSQL logical dump/restore. This does not exercise continuous WAL archiving or point-in-time recovery.

