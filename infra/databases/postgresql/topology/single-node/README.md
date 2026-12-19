# Local single-node PostgreSQL

This Compose stack is for disposable local connectivity work. It creates one database and one non-superuser application login, maps PostgreSQL only to `127.0.0.1:54329`, and stores data in a named Docker volume. The bootstrap admin is local-only and must not be reused by application processes.

After starting the local stack, the URL shape is:

```text
postgresql://<APP_DB_USER>:<APP_DB_PASSWORD>@127.0.0.1:<POSTGRES_HOST_PORT>/<APP_DB_NAME>?sslmode=disable
```

Set that URL directly under the existing database environment variable required by the app or migration command being run. `APP_DB_*` values in this directory configure only the local Compose bootstrap; they are not new GrooveHub application settings.

This one-database example is not a complete Platform deployment. Platform runtime services use dedicated database URLs and roles, and the deployment runbook documents separate School and Internal Tool database ownership. Provision the required databases and logins before running those workloads together. Local `sslmode=disable` must never be used for remote hosts.

The volume is persistent across container replacement. For a fully disposable reset, stop the stack and deliberately remove its named volume; that operation deletes local data. Production data is never managed by this Compose file.

