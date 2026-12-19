# Staging environment

Use isolated databases, roles, NATS credentials, workload keys, and frontend domains. Store PostgreSQL backups under a dedicated mounted path on the staging VPS. Never fall back to production endpoints. Configure values in Coolify; this directory must not contain secret values.

Staging acceptance includes application-to-database TLS, existing migrations, health/readiness, auth and CSRF through the intended ingress, backup restore, and release rollback checks.

