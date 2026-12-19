# R2 bucket and access contract

| Environment | Bucket purpose | S3 API region | Token access | Lifecycle decision |
|---|---|---|---|---|
| Staging | PostgreSQL backups/WAL | `auto` | Object read/write for backup; read-only restore credential if supported by the workflow | Short staging retention after restore checks. |
| Staging | DB audit archive (optional) | `auto` | Separate read/write token | No pruning until archive validation and approval. |
| Production | PostgreSQL backups/WAL | `auto` | Dedicated backup token scoped to the one bucket | Preserve all WAL needed by retained base backups. |
| Production | DB audit archive (optional) | `auto` | Separate archive token and restore reader | Legal-hold and retention rules decided before export. |

No bucket names, account IDs, token values, or lifecycle durations are configured. Create tokens scoped to the specific bucket and environment. Store the Access Key ID and Secret Access Key as Coolify secrets. Do not use an account-wide token in a workload.

The R2 S3 API does not currently support S3 `PutBucketPolicy` or S3 Object Lock APIs. Use R2's own token permissions and supported lifecycle controls; do not assume AWS S3 control-plane parity.

