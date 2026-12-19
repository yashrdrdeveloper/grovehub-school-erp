# Local infrastructure stack

The startup script creates one private Docker network and starts the component Compose files independently under one project name. It expects local-only `.env` files for PostgreSQL, NATS and Grafana. NATS client, PostgreSQL, Prometheus, Grafana and monitoring ports bind to loopback only.

From the repository root, run `make local-setup` for the guided end-to-end local startup. It prepares ignored env files, starts local infrastructure, creates database roles, applies schemas and permissions, initializes the first Registry operator, creates and activates the School and Internal Tool projects through Registry, starts all three backends, and checks their health. Optional Gmail/Outlook credentials are prompted for with terminal echo disabled.

Run `make local-setup-env` only when you want to prepare or update env files without starting services. It will direct you back to `make local-setup` for the guided startup. Existing root `.env` values are backed up under ignored `.runtime/local-setup/backups/` before setup changes them.

Then start the local infrastructure:

```sh
./infra/environments/local/start.sh
```

The local `.env` holds shared stack names and host ports; service `.env` files hold credentials. PostgreSQL creates one local app database/login and a separate `pg_monitor` exporter login. Platform uses six schemas in that same database, with a different runtime login for each service. `make local-setup` creates runtime URLs, applies database roles and service schemas, grants and checks service permissions, and verifies the runtime logins. These database setup steps do not need to be run manually.

`edge-gateway.env.example` records the local backend target mapping. Platform's systemd override uses port 8080 while Edge Gateway's built-in default is 8001; the example sets the local target to 8080. School and Internal Tool backend listeners match their Edge defaults at 8002 and 8003. Copy it to `edge-gateway.env` before starting the existing Edge Gateway command; the infrastructure Compose stack does not consume it.

To run the Edge Gateway locally, copy its example environment file, load it into the shell, and run the existing command from the Edge Gateway module:

```sh
cp infra/environments/local/edge-gateway.env.example infra/environments/local/edge-gateway.env
set -a
. infra/environments/local/edge-gateway.env
set +a
cd backend/projects/edge-gateway
GOWORK=off go run ./cmd
```

The gateway can only report backend readiness after the three application processes are started with their own valid runtime configuration. This local Compose stack does not supply those workload/database/service settings.

`stop.sh` removes containers but retains named volumes. Deliberate volume removal is a separate destructive local-data operation and is not automated here.

After startup, `./infra/environments/local/check.sh` verifies local service health, NATS username/password authentication, the PostgreSQL app login, and both exporter scrape targets.

## Backend application environment

The repository-root `.env.example` is the local backend process template. `make local-setup-env` merges missing settings into the ignored root `.env` and preserves existing external OAuth values unless you replace them in the prompt. Platform and Edge Gateway start scripts load this file. School and Internal Tool `make start` targets load it too. Keep all real values in the ignored `.env`.

For Platform, `DATABASE_URL` is the local migration login. The six runtime URLs use their matching `groovehub_<service>_runtime` login and may all target the same local database. The local setup SQL creates the six login roles; apply it before migrations.

The local NATS URL in the root template uses host port `14222`, matching this Compose stack. Set its username and password to the same local values as `NATS_USERNAME` and `NATS_PASSWORD` in `infra/messaging/nats/.env`.

School and Internal Tool require Platform Registry project IDs. `make local-setup` creates them through Registry and writes the returned UUIDs to `.env`; env-only setup preserves only UUID-shaped IDs and clears labels or guessed values. It generates workload keys locally. The project servers can pass health checks before service-specific workload grants are provisioned; restricted School/Internal Tool calls to Platform require those grants. Local caller key material is saved under ignored `.runtime/local-setup/keys/`. OAuth credentials and gRPC TLS settings are optional unless those features are being exercised.

