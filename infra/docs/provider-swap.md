# PostgreSQL URL and provider switching

GrooveHub consumes a PostgreSQL-compatible URL through the existing environment variable owned by each application or operator command. Provider identity is not a new application setting.

Example URL shape (illustrative only):

```dotenv
postgresql://app_role:<password>@private-db.example:6432/app_database?sslmode=verify-full
```

Use the provider's supported hostname, port, database, login, TLS mode and CA options. Never put a real credential in this repository, a frontend build variable, an image, or a log.

## Existing application settings

| Consumer | Existing setting / contract | Provisioning rule |
|---|---|---|
| Platform service runtimes | Service-specific `*_DATABASE_URL` values | Keep one dedicated runtime login and database boundary per service. |
| Platform operator and migration commands | `DATABASE_URL`; preserve optional `AUDIT_DATABASE_URL` behavior | Use a separate, controlled release environment with migration permissions. |
| School | Existing School-owned URL configuration documented by deployment runbooks | Confirm the exact name in the release being deployed; do not introduce a replacement variable. |
| Internal Tool | Existing Internal Tool-owned URL configuration documented by deployment runbooks | Confirm the exact name in the release being deployed; keep its database isolated. |

The exact School and Internal Tool setting names are a Phase 0 verification item. Do not assume that `DATABASE_URL` is shared across processes or use it to override an existing service-specific setting.

## Switching from self-hosted to managed PostgreSQL

1. Provision the same logical databases, roles, grants, extensions and supported schema prerequisites on the target provider.
2. Rehearse data transfer and writes synchronization. A URI change does not copy or synchronize data.
3. Verify the current application driver against provider TLS, CA validation, pooler mode, prepared statements and connection limits.
4. Run the existing migrations with the current migration command and an authorized migration role.
5. Update each relevant Coolify runtime secret under its existing variable name and restart/redeploy the workload so it reconnects.
6. Verify connected database/user identity, readiness, migration versions, application behavior, and backup coverage.
7. Keep the previous database intact until cutover and recovery checks pass. Do not roll back to a stale database after writes have reached the new provider without a reconciliation plan.

Switching back follows the same process. The same URL contract does not guarantee equivalent provider features, automatic data movement, or transparent failover of in-flight operations.

## Connection policy

- The application endpoint is writer-only by default.
- Keep `AUDIT_DATABASE_URL` semantics as currently implemented; do not silently merge or relocate Audit data.
- Do not add `DATABASE_WRITE_URL`, `DATABASE_READ_URL`, provider selectors, or application-managed pool routing.
- Do not place database URLs in frontend configuration or static assets.

