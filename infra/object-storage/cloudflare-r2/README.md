# Cloudflare R2

R2 is an optional S3-compatible object-storage provider. It is not a PostgreSQL endpoint. Set the account-specific R2 endpoint and `auto` region in S3 clients. R2 API credentials can be scoped to selected buckets and object read/write permissions; use separate tokens per purpose and environment.

| Purpose | Example bucket name | Credential scope |
|---|---|---|
| PostgreSQL base backups and WAL | `groovehub-<env>-postgres-backups` | Backup writer only; read access for restore operators. |
| Database-audit archives | `groovehub-<env>-db-audit-archives` | Approved archive writer and separate read/restore operator. |
| Application files and media | `groovehub-<env>-application-files` | Separate from database backup credentials; only if existing application behavior uses object storage. |

These are naming examples. No buckets have been created. Bucket location, retention, deletion protection, legal hold, data residency, and cost limits need operator decisions.

Do not rely on S3 bucket policies or S3 Object Lock without verifying current R2 support. Use R2 API token scope for access boundaries and R2-supported lifecycle/configuration features. Test restore and retention semantics before allowing deletion. Keep every required WAL chain until its base backup is outside the approved recovery window.

For application objects, confirm existing application contracts and access controls first. No backend code or frontend credentials are added by this infrastructure project.

R2's S3 compatibility is partial. Confirm the selected tool's required operations against the current [compatibility matrix](https://developers.cloudflare.com/r2/api/s3/api/) before production use.

