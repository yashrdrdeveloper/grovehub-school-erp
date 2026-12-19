# WAL-G backup configuration

WAL-G is an optional database-host backup component. The default `wal-g.env.example` writes to a filesystem path on the VPS. Mount a durable backup directory, separate from PostgreSQL's data directory, and make it accessible to the WAL-G process. The backup path must have capacity monitoring and tested restore access.

The separate `wal-g.s3.env.example` is optional for S3-compatible storage such as MinIO. The `AWS_*` names are WAL-G's standard environment variable names; MinIO credentials are valid there and do not require an AWS account. A VPS alone does not provide an S3 endpoint: MinIO must be deployed and operated separately if this option is selected.

For initial single-VPS use, local filesystem backups are simple but share the VPS's disk and failure domain. They do not protect against loss of the VPS or its storage. Add an independently hosted copy before treating backups as disaster recovery. WAL-G supports filesystem and S3 storage, documented in its [storage configuration](https://github.com/wal-g/wal-g/blob/master/docs/STORAGES.md).

Before enabling retention cleanup, prove a full backup plus the required WAL chain can be restored in isolation. Alert on backup age, oldest unarchived WAL, storage headroom, and restore-chain verification. Retention values require an approved recovery and legal-hold policy. The templates contain no real paths, buckets, or credentials.

