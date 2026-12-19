# GrooveHub Infrastructure

Infrastructure definitions and operations for GrooveHub, kept separate from application code under this repository's `infra/` directory. These files do not provision production resources by themselves.

## Architecture

- Coolify manages application and infrastructure deployments.
- PostgreSQL is an independently operated resource. GrooveHub receives PostgreSQL-compatible connection URLs through its existing runtime or migration environment settings.
- The initial self-hosted option is a single PostgreSQL 17 host with a private writer endpoint. Managed PostgreSQL can replace it by supplying compatible URLs under the same application environment names.
- NATS and observability are independently configured resources. PostgreSQL backups can use a mounted VPS filesystem path; S3-compatible storage is optional.
- Production infrastructure, paid services, live data, and secrets are outside this repository until explicitly approved.

See [architecture](docs/architecture.md), [provider switching](docs/provider-swap.md), and [Coolify resource mapping](platforms/coolify/applications.md).

## Layout and ownership

```text
infra/
├── databases/postgresql/       # PostgreSQL topology, roles, and backup config
├── messaging/nats/             # NATS config and local deployment
├── observability/              # Prometheus, Grafana, and exporters
├── environments/{local,staging,production}/
│   └── local/
│       ├── constants/          # Shared local stack defaults and resource paths
│       ├── helpers/            # Docker Compose and local network operations
│       └── start.sh, stop.sh, check.sh
├── platforms/coolify/          # Coolify resource and secret guidance
├── object-storage/             # Optional provider-specific storage contracts
└── tests/                      # Infrastructure-level verification
```

Each resource directory owns its Compose configuration and service settings. Local entry points are short orchestration flows: they load the shared local constants, source focused health/service helpers, and call those operations in order. `tests/helpers/` holds the container-side backup procedure, while the test entry point only prepares and invokes it. Helpers are sourced by their entry points and are not standalone commands. Provider-specific settings stay with their resource owner. Add another environment overlay only when its configuration differs from the local defaults.

## Local infrastructure stack

The local stack is disposable development infrastructure and binds host ports only to loopback. It includes PostgreSQL, NATS JetStream, Prometheus exporters, Prometheus, and Grafana. It is not a production topology.

```sh
cp infra/environments/local/.env.example infra/environments/local/.env
cp infra/databases/postgresql/topology/single-node/.env.example infra/databases/postgresql/topology/single-node/.env
cp infra/messaging/nats/.env.example infra/messaging/nats/.env
cp infra/observability/.env.example infra/observability/.env
# Replace local placeholder secrets in all three files.
./infra/environments/local/start.sh
```

The local PostgreSQL URL shape is documented in `infra/databases/postgresql/topology/single-node/README.md`; local NATS listens at `nats://127.0.0.1:14222`. Map these endpoints to the existing environment names owned by the target application. This repository does not add a new application environment variable. Stop the stack with `./infra/environments/local/stop.sh`; volumes are retained.

## Current status

- Local PostgreSQL, NATS, exporters, Prometheus and Grafana Compose definitions: running on this laptop with generated ignored local credentials.
- Local health/auth, exporter-scrape, PostgreSQL app-login, and logical backup/restore checks: passed.
- Coolify, optional S3-compatible storage, HA, continuous WAL archiving, and PITR: operating contracts/templates documented; no VPS or production resources configured.
- GrooveHub application startup/migrations against this local database: still require the exact project runtime URLs and Platform schema grants; no application code or environment files were changed.

