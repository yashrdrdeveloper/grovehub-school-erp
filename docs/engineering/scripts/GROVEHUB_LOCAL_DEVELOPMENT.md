# GroveHub Local Development

> **Status:** Mandatory GroveHub local-development standard  
> **Applies to:** backend developer startup, Air hot reload, Swagger startup, local infrastructure startup, local observability startup, process ownership, Go module refresh, and local backend telemetry configuration  
> **Precedence:** This file is authoritative for GroveHub local development command semantics when an older generic example conflicts with it.

---

## 1. Command Semantics

The stable commands have different purposes:

```text
make backend-start
    -> build and run one backend binary
    -> no hot reload

make backend-dev
    -> run Air in the foreground
    -> hot reload enabled

make nats-start
    -> start local NATS JetStream
    -> use persistent Docker volume for JetStream state

make nats-stop
    -> stop/remove only the local NATS container
    -> preserve the JetStream data volume

make nats-status
    -> report NATS container/health/endpoints/persistent volume

make dev-start
    -> prepare local environment values without repeating optional OAuth prompts
    -> start PostgreSQL, NATS JetStream, exporters, Prometheus, and Grafana
    -> initialize runtime roles, schemas, and service grants
    -> run Platform through Air and start the Edge Gateway
    -> register and activate School and Internal Tool project IDs
    -> prompt for stable tenant external references, register and activate one tenant per project
    -> create the first local Identity account and add project memberships for the same account
    -> start School and Internal Tool
    -> start the School frontend when that project exists in the checkout
    -> check infrastructure and all application health endpoints
    -> start Swagger only when DEV_SWAGGER=1
    -> hot reload enabled for Platform

make dev-start-with-logs
    -> start the complete dev-start stack
    -> start the local OpenTelemetry collector
    -> export GroveHub logs, traces, and metrics to Grafana Cloud

make dev-stop
    -> stop any managed frontend, Swagger, School, and Internal Tool
    -> stop the Edge Gateway and managed backend/Air process
    -> stop PostgreSQL, NATS, exporters, Prometheus, and Grafana
    -> preserve database and NATS data volumes
    -> stop the optional local OpenTelemetry collector

make dev-status
    -> check local infrastructure, Platform, Edge, School, Internal Tool, and Swagger
```

`make local-setup` and `make dev-start` register and activate the School and Internal Tool projects, then prompt for a stable external reference and register one active Registry tenant under each project. The returned tenant UUIDs and references are saved in the ignored repository `.env`. `make local-setup` then provisions local Identity access: one account can have active memberships in both projects and keeps the same password. To perform Registry onboarding separately against an already running local Platform, use `make project-onboard`.

Do not route `dev-start` or `dev-start-with-logs` through a one-time backend binary.

---

### Optional service database migrations

`make dev-start` initializes runtime roles and executes `make db-schema-init` through the local setup coordinator. For each registered service, a missing `migrations/` directory or a directory containing no `*.sql` files is a legitimate **no-op**, logged as a skip. Services with actual SQL migrations must still propagate Goose/database failures.

## 2. Local NATS JetStream

The local messaging broker is NATS JetStream.

Canonical development defaults:

```text
container = grovehub-nats
image     = nats:2.11.9-alpine
client    = nats://127.0.0.1:4222
monitor   = http://127.0.0.1:8222
volume    = grovehub-nats-data
store     = /data
```

NATS is managed by:

```text
scripts/infrastructure/nats/runtime/start.sh
scripts/infrastructure/nats/runtime/stop.sh
scripts/infrastructure/nats/runtime/status.sh
```

The container is disposable. The named volume is not.

`nats-stop` and `dev-stop` must preserve `grovehub-nats-data` so normal stop/start cycles, application restarts, and container recreation do not delete JetStream state.

Deleting/resetting the JetStream volume is a separate destructive operation and must never be implicit in ordinary stop/start commands.

Ports may be overridden through the Make interface:

```bash
make nats-start NATS_CLIENT_PORT=4223 NATS_MONITOR_PORT=8223
```

The root Makefile remains thin; Docker/runtime orchestration belongs in `scripts/infrastructure/nats/` and must reuse `scripts/lib/container.sh`.

---

## 3. Git Pull and File Changes

Air watches the local backend source tree.

After a developer runs:

```bash
git pull
```

changes to watched backend files must trigger a rebuild and process restart automatically.

Current watched extensions include:

```text
.go
.mod
.sum
```

Air does not perform `git pull` itself. It reacts to filesystem changes produced by the developer, editor, generator, or Git operation.

---

## 4. Dependency Refresh

The backend must synchronize the Go module graph before compiling when dependencies may have changed.

Canonical module synchronization is:

```bash
go mod tidy
```

This is intentionally different from `go mod download`.

`go mod download` may populate the module cache without producing every checksum entry required by a package build. A fresh clone or a branch that added new imports can therefore still fail with:

```text
missing go.sum entry for module providing package ...
```

Canonical Air behavior is:

```text
.go / go.mod / go.sum changes
        ↓
Air detects change
        ↓
scripts/backend/build/air.sh
        ↓
go mod tidy
        ↓
go build
        ↓
old backend process stopped
        ↓
new backend process started
```

The same shared module synchronization helper is used by ordinary backend build/setup paths.

Do not use `go get` as automatic development bootstrap because it can intentionally change selected dependency versions.

`backend/go.sum` is repository state and should be committed whenever dependency resolution changes it. Do not gitignore `go.sum`.

---

## 5. Process Ownership

The repository owns one backend PID file:

```text
.runtime/pids/backend.pid
```

That PID may represent either:

```text
one-time GroveHub backend binary
or
Air supervising the development backend
```

Stop/status logic must recognize both forms and must never use broad `pkill` or `killall` commands.

`make dev-stop` must safely stop the Air supervisor and its managed backend process.

Containerized development dependencies use explicit container names and are stopped by exact name only.

---

### Existing backend on port 8080

`dev-start` first trusts only a running process with a verified repository PID file. If that file is stale or missing, it may **recover** a running Air supervisor only when `lsof` identifies the listener and the parent process executable and working directory match this checkout's Air installation and backend directory. This prevents duplicate Air instances and preserves hot reload. If port 8080 is occupied by anything else, startup **must refuse to take over**, print the listener with `lsof -nP -iTCP:8080 -sTCP:LISTEN`, and ask the developer to inspect and stop only the confirmed conflicting process. Never run indiscriminate `pkill`, `killall`, or an unconditional `kill` against the port occupant.

## 6. Logs

Both one-time and Air-backed development startup write backend output to:

```text
.runtime/logs/backend.log
```

To watch rebuilds locally:

```bash
tail -f .runtime/logs/backend.log
```

A successful Air reload should show the module-sync, build, and restart sequence in this log.

Shell messages such as `[INFO] Starting GroveHub backend` and Air watcher/build lines are developer tooling output and are not controlled by the application log-level setting. The local OpenTelemetry filelog receiver drops non-JSON developer-tooling lines before exporting to Grafana, so the Grafana application-log stream contains only structured GroveHub records.

The collector must translate the structured GroveHub `level` field into the OpenTelemetry log record severity (`SeverityNumber`/`SeverityText`) explicitly. Grafana/Loki level detection must not be left to inference from the JSON body. For example, a GroveHub request record with `level=ERROR` for HTTP 404 must arrive in Grafana as OpenTelemetry `ERROR` severity.

The collector also maps structured GroveHub `service` and `serviceKey` fields into resource attributes so logs use the same logical service identity as traces and metrics.

---

## 7. Application Log Levels

Local backend application log levels are configured through the root `.env` file using:

```env
GROVEHUB_LOG_LEVELS=ERROR,WARN
```

The value is a comma-separated exact-match list. Supported values are:

```text
DEBUG
INFO
WARN
ERROR
```

Rules:

1. Matching is case-insensitive.
2. Whitespace around values is ignored.
3. Duplicate values are harmless.
4. Unknown values are configuration errors and the backend must fail startup clearly.
5. If `GROVEHUB_LOG_LEVELS` is absent or empty, the compatibility default is `INFO,WARN,ERROR`.
6. This is exact selection, not minimum-threshold semantics. `ERROR,WARN` emits only WARN and ERROR. `DEBUG,ERROR` emits only DEBUG and ERROR.
7. Filtering happens at the GroveHub application logger before logs are written to `.runtime/logs/backend.log`; filtered-out application records therefore are not shipped to Grafana by the local collector.

---

## 8. Trace and Metric Controls

Local tracing and metric export are configured through the root `.env` file:

```env
GROVEHUB_TRACE_SAMPLE_RATIO=1.0
GROVEHUB_METRIC_EXPORT_INTERVAL=15s
OTEL_SERVICE_VERSION=dev
OTEL_DEPLOYMENT_ENVIRONMENT=local
```

Rules:

1. `GROVEHUB_TRACE_SAMPLE_RATIO` is `0.0` through `1.0`; local development defaults to `1.0`.
2. `GROVEHUB_METRIC_EXPORT_INTERVAL` must remain at least 5 seconds; the default is 15 seconds.
3. `OTEL_SERVICE_VERSION` is attached to telemetry resources.
4. `OTEL_SERVICE_INSTANCE_ID` is optional; when absent the backend creates a local `<hostname>-<pid>` instance ID.
5. The application owns logical service identities such as `LAUNCHER (EDGE)` and `IDENTITY`; `OTEL_SERVICE_NAME` in local collector configuration is only a fallback for records that lack a service identity.
6. Changing root `.env` telemetry values does not trigger Air. Restart the backend/dev stack after changing them.

The backend startup scripts may load the root `.env`, but only application runtime variables explicitly approved for the backend are exported to the ordinary backend process. Grafana Cloud credentials are used by the collector and must not be exported merely to configure application logging/metrics.

---

## 9. Local Observability Flow

```text
GroveHub backend
  ├── structured application logs
  ├── OpenTelemetry traces
  └── OpenTelemetry metrics
          ↓
local OpenTelemetry Collector
          ↓
Grafana Cloud
  ├── Loki
  ├── Tempo
  └── Prometheus/Mimir
```

Use `docs/engineering/observability/GROVEHUB_OBSERVABILITY.md` for canonical service identities, metrics, dashboard filters, sampling, cardinality, and alert rules.

---

## 10. Mandatory Agent Rules

When changing local developer startup:

1. Preserve the command semantics in this document.
2. Keep the root Makefile thin.
3. Put orchestration in `scripts/`.
4. Reuse shared process/toolchain/module/environment/container helpers.
5. Keep `backend-start` production-like and non-reloading.
6. Keep `dev-start` and `dev-start-with-logs` Air-backed.
7. Start required local infrastructure dependencies before the backend.
8. Ordinary NATS stop/recreate must preserve the JetStream data volume.
9. Ensure pulled `.go`, `go.mod`, and `go.sum` changes trigger a rebuild.
10. Use `go mod tidy` to synchronize the module graph before builds that must self-heal after dependency changes.
11. Treat `backend/go.sum` as committed repository state.
12. Preserve `GROVEHUB_LOG_LEVELS` exact-list semantics and supported values.
13. Do not silently fall back when an explicitly configured log level is invalid.
14. Keep telemetry runtime variables explicit; do not export unrelated `.env` secrets into the backend process.
15. Keep local collector filelog export limited to structured GroveHub application records; do not ship Air/watch/build chatter as application logs.
16. Map GroveHub structured `level` to OpenTelemetry severity explicitly before export; do not rely on Grafana/Loki inferred level detection for application severity.
17. Keep log resource service identity aligned with trace/metric service identity.
18. Preserve traces + metrics export in `dev-start-with-logs`, not only log shipping.
19. Never add broad process termination.
20. Report the actual start/stop/hot-reload/infrastructure/telemetry validation performed.

---

## Backend Custom Formatting

`make backend-format` runs the repository-owned Go formatter at
`scripts/backend/format/groovefmt/main.go`. Supported scopes include
`FORMAT_SCOPE=all`, `FORMAT_SCOPE=foundation`, and `FORMAT_SCOPE=integration`.

The formatter first applies standard `gofmt` (imports, indentation, spacing, and
blank lines between top-level function, type, and constant declarations), then
compacts multiline function/method/interface signatures onto one line, dropping
trailing commas used only for multiline parameter lists. Interface members remain
consecutive as in idiomatic Go. Signatures containing comments or raw string
literals are not flattened, and generated files are not modified.

The formatter checks that the resulting Go source still parses and is designed
to be idempotent. Use `go test ./scripts/backend/format/groovefmt/...` from a module
containing the tool, or `GO111MODULE=off go test scripts/backend/format/groovefmt/*.go`
from the repository root to run its isolated standard-library-only tests.

## Frontend HTTPS preview (Cloudflare Quick Tunnel)

`make frontend-start`, `make dev-start` and `make dev-start-with-logs` start a managed Quick Tunnel when `cloudflared` is installed. Install on macOS with `brew install cloudflared`. The console prints the local Vite URL and temporary HTTPS URL; `make frontend-status` and `make dev-status` report it again. Open the HTTPS URL on a phone. Quick Tunnel URLs change on tunnel restart. The scripts reuse the managed tunnel while running, stop it with `frontend-stop`/`dev-stop`, and retain the log in `.runtime/logs/frontend-tunnel.log`. If cloudflared is missing or startup fails, local development remains available. `FRONTEND_TUNNEL=0` disables the tunnel and closes a managed existing one.

Quick Tunnels are public: anyone with the link can reach the Vite development server and its existing API proxy. Use test data only; for sensitive data use a named tunnel protected by Cloudflare Access instead. Vite allows only the exact generated hostname, not the whole trycloudflare.com domain. The development proxy maps only that hostname's exact same-origin browser requests to the configured loopback origin; backend session and CSRF checks remain unchanged. This assumes the usual loopback IDENTITY_ALLOWED_ORIGIN configuration; custom backend origins are not automatically overridden. The backend, database, Swagger and NATS ports are not tunneled separately. If a different tunnel URL is allocated, the managed Vite process restarts to apply its exact host allowlist. A running named tunnel configuration in the default cloudflared config directory may prevent Quick Tunnel creation; do not delete it automatically.
