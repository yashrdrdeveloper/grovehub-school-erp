# internal-tool cmd

Executable entrypoint; keep process orchestration separate from business implementation.

## Local Registry catalog provisioning

Create an active, independent Internal Tool project in Registry and an environment and immutable GLOBAL Integration provider-list template in Internal Tool first. From `backend/projects/internal-tool` run:

```sh
GOWORK=off go run ./cmd/catalog-workload-config NEW_DIRECTORY INTERNAL_TOOL_PROJECT_UUID ENVIRONMENT_CODE TEMPLATE_UUID
```

Review and apply `catalog-grants.sql` to the local Platform database after Registry migrations 000008 and 000015 (psql with ON_ERROR_STOP). Source `internal-tool.env` only in the Internal Tool process alongside its database and other settings. The generated origin is loopback Platform port 8080. The transaction creates one project-owned workload (issuer/subject internal-tool), one 30-day public key and non-delegating PLATFORM grants for the Integration provider catalog and Launcher service configuration API. It does not create projects, tenants, templates or School grants. It intentionally fails on existing workload/key conflicts; rotate existing credentials through Registry administration, not by rerunning the insert. The command never executes SQL or connects to either database. A new directory is required; files have private permissions. If file creation fails, discard the incomplete directory and regenerate in a new one. Never commit or share the private environment file.
