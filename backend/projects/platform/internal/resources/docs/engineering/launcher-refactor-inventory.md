# Phase 12 — Launcher and Application Lifecycle Inventory

## Result

Phase 12 closes the remaining Launcher, shared bootstrap, command and lifecycle gaps. CMD creates the process signal context and passes it through the context-aware Platform command contract. Startup/build work uses that process context; worker lifetime is detached from process cancellation and is explicitly stopped after HTTP draining. The application runtime owns rollback and closes service runtimes before their database pools.

## Final structure and ownership

```text
launcher/
├── launcher.go                         # public implementation references
└── internal/src/
    ├── bootstrap/
    │   ├── bootstrap.go                # contracts and references
    │   ├── helpers/cleanup.go           # synchronized cleanup owner
    │   └── impl/
    │       ├── bootstrap.go            # build orchestration
    │       ├── database.go              # pool and role validation
    │       ├── gateway.go               # service route/gateway composition
    │       ├── health.go                # bounded readiness composition
    │       ├── middleware.go            # edge traffic policy composition
    │       ├── runtime.go               # terminal application lifecycle
    │       ├── runtime_database.go      # runtime pool ownership and identity
    │       ├── services.go              # ordered typed service composition
    │       └── run.go                   # process lifecycle
    ├── config/database/                 # runtime and operator environment config
    └── operations/command/
        ├── bootstrap/                   # command composition contract
        ├── bootstrap/impl/              # command registration and execution
        └── registry/                    # context-aware dispatch
```

The shared Platform `Runtime.Start` contract is `Start(startupCtx, workerCtx)`. `BuildAll` returns partially constructed runtimes together with a construction error; the application coordinator takes ownership of their rollback. `StartAll` does not compete for rollback ownership. Six service runtimes follow the shared two-context contract, and there is one generic worker lifecycle implementation in `libs/platform/bootstrap`.

## Command contract and context flow

`libs/platform/command.Command.Run` now accepts `context.Context`. CMD signal handling, Launcher dispatch, command strategies, and operator operations pass the active context onward. Migration and RBAC database construction use bounded child contexts derived from the command context. Audit replay/storage and Identity bootstrap/reconciliation/provision commands retain their existing CLI names, arguments and exit codes. Operator registration constructs only the required operator contracts; it does not start HTTP services or workers. School and Internal Tool do not implement this Platform command interface.

The public Launcher package and shared Platform bootstrap package contain contracts, aliases, generic constructors where required, and implementation references. Command composition is under `operations/command/bootstrap/impl`; dispatch and strategies reject nil or typed-nil dependencies using Core null checks. Registration rejects empty, duplicate and reserved names and invalid migration targets before returning a usable registry.

## Startup, worker lifetime and cleanup ownership

```text
process context ── construction and startup
       │
       ├── detached worker lifetime ── HTTP drain ── cancel and join workers
       └── bounded independent shutdown context ── runtime close ── DB pools
```

The application binds HTTP before starting runtimes. Service startup observes process cancellation; worker contexts remain live while the server drains. `Serve` returns after HTTP shutdown, then application `Close` stops runtimes and closes pools. On startup failure, the same application runtime coordinator closes the server and rolls back all acquired resources. A bounded independent context is used after process cancellation.

Cleanup has `OPEN → CLOSING → CLOSED` states. Registration is synchronized and rejected after closing begins. Callbacks run once in reverse acquisition order; repeated closes observe the same result. Shared `CloseAll` also runs in reverse dependency order and stops on the first runtime error or shutdown-context expiration, reporting the failing runtime index. Earlier service dependencies therefore remain open when a dependent runtime has not confirmed shutdown. The Launcher registers runtime closure ahead of pool closure; an incomplete runtime close stops the cleanup stack before any database pool callback runs.

Application shutdown uses one `ApplicationShutdownTimeout` for service runtimes, Launcher cleanup, build-failure rollback and process shutdown. Construction rollback uses a fresh context independent of the canceled build context, joins rollback errors with the original construction failure, and returns when the bounded wait expires. If a callback ignores cancellation, the cleanup owner continues to hold the resource stack and does not start dependent pool closure; the process receives the timeout error and follows the bounded termination policy.

## Dependency graph

The validated construction order remains Registry, Infrastructure, Foundation, Integration, Identity and Audit:

| Service | Construction dependencies | Deferred runtime dependency |
|---|---|---|
| Registry | — | — |
| Infrastructure | — | — |
| Foundation | Registry, Infrastructure | — |
| Integration | Registry, Infrastructure | Identity |
| Identity | Registry, Foundation, Infrastructure, Integration | — |
| Audit | Registry, Infrastructure, Identity | — |

The registration validator checks required service presence, duplicate names/dependencies, missing builders, self/unknown dependencies, construction ordering and deferred dependency existence. Integration binds the typed Identity verifier after all service runtimes have been built and before startup.

## Database configuration and resource ownership

`config/database` owns environment reads and validates runtime settings for all six service databases before application resources are acquired. Operator business and Audit configuration are loaded independently so an isolated operator command does not require unrelated runtime URLs. Pool limits, defaults and established environment names are preserved.

Runtime pools use only service-specific DSNs and the dedicated runtime role; there is no `DATABASE_URL` fallback. Operator pools retain migration-owner behavior and Audit's explicit/separate-database behavior. Audit uses `AUDIT_DB_MAX_OPEN` and `AUDIT_DB_MAX_IDLE` with Audit defaults for every independently opened Audit pool, including a `DATABASE_URL` fallback when no shared business pool exists. When the shared business pool exists and no Audit URL is configured, it is borrowed without an extra pool or close callback. `runtime_database.go` registers each pool with cleanup immediately after open, verifies its PostgreSQL identity once, caches that identity, and compares later service pools against it. Nil/typed-nil pools and unknown service names are rejected. Core's context-aware database opener is used where the command context must reach connection setup.

## Readiness and traffic acceptance

`health.go` composes `/health` and `/ready`. Liveness remains available before startup and during draining. Readiness is false before startup, while draining, when any required pool ping fails, or when a required runtime is not ready. The database and worker probes share a bounded context. Optional health providers remain optional.

`middleware.go` keeps health endpoints available while rejecting new business traffic with 503 before startup or during draining. Requests already accepted by the HTTP server may finish during graceful drain. Transient runtime readiness failures affect deployment readiness; the edge does not globally reject unrelated business routes after startup. Protected route authorization remains owned by the existing gateway and service policies.

## Public and shared entrypoints

- `launcher/launcher.go` exposes implementation references for Run, command execution and logger/database constructors.
- `libs/platform/bootstrap/bootstrap.go` exposes shared contracts and implementation references; only generic constructors require function bodies.
- `operations/command/bootstrap/bootstrap.go` is a reference facade; composition is internal.
- CMD remains the sole process `os.Exit` boundary and imports only the Launcher entrypoint plus standard library packages.

## Files moved, removed or renamed

- Moved Launcher command composition from `operations/command/bootstrap/bootstrap.go` into `operations/command/bootstrap/impl/bootstrap.go`; execution now lives in `operations/command/bootstrap/impl/execution.go`.
- Moved runtime database acquisition, PostgreSQL identity checks and cleanup ownership into `bootstrap/impl/runtime_database.go`; environment loading is in `config/database/database.go`.
- Separated readiness handler composition into `bootstrap/impl/health.go` and edge traffic composition into `bootstrap/impl/middleware.go`; `gateway.go` now contains service gateway composition.
- Renamed `serviceConfiguration` to `serviceconfiguration` and `serviceConfiguration.go` to `serviceconfiguration.go`.
- Removed obsolete context-free Platform command implementations and the old Cleanup `Add`/`Close` methods. No legacy Platform command interface remains.
- No domain/service business logic was moved into Launcher.

## Verification evidence

Results below are from this Phase 12 implementation run on branch `refactor-next`.

| Check | Result | Evidence |
|---|---|---|
| Annotation generation | Passed | `bash scripts/backend/generation/annotations.sh`; overlay generated successfully. |
| Platform build | Passed | `make backend-build`. |
| Platform full tests | Passed | `make backend-test`, including Launcher and all six service package test trees. |
| Backend lint and architecture | Passed | `make backend-lint`; Platform boundary, Identity consistency and 43/43 entity ownership checks passed. |
| Full Platform vet | Passed | `GOWORK=off go vet -p=1 -overlay=.generated/overlay.json ./...` from `backend/projects/platform`. |
| Lifecycle and cleanup race tests | Passed | `GOWORK=off go test -race ./bootstrap/... ./command/...` in `backend/libs/platform`, plus `GOWORK=off go test -race -vet=off -overlay=.generated/overlay.json ./launcher/internal/resources/tests/unit-test/bootstrap/... ./launcher/internal/resources/tests/unit-test/config/database` in `backend/projects/platform`. |
| Shutdown dependency protection | Passed | Shared lifecycle tests assert reverse order, stop-on-dependent-error, no dependency close after failure, context cancellation, and nil/typed-nil handling; Launcher cleanup test verifies runtime failure protects earlier runtimes and DB pools. |
| Bounded construction rollback | Passed | Launcher rollback tests verify independent context, preserved construction/cleanup errors, callback timeout, and exactly-once cleanup with a short injected timeout. |
| Audit operator pool configuration | Passed | Config tests cover explicit and fallback URLs, Audit pool defaults/overrides, shared-pool reuse, and missing configuration; existing pool tests verify borrowed versus owned close behavior. |
| Runtime database identity and role ownership | Passed | Launcher unit tests verify cached identity and mismatch cleanup; disposable PostgreSQL 17 applied all six migrations and passed `grant-platform-runtime-roles.sql` plus `check-platform-runtime-roles.sql`. |
| CMD coverage | Passed | `make unit-coverage package=cmd`: 4/4 statements (100%). |
| Operator coverage | Passed | `python3 scripts/testing/coverage/platform_operator.py`: 513/513 statements (100%). |
| School build/tests | Passed | `make school-backend-build`; `make school-backend-test`. |
| Internal Tool build/tests | Passed | `make internal-backend-build`; `make internal-backend-test`. |
| Module dependency checks | Passed | `check-project-dependencies.sh` from Core, Platform library, Platform project, School and Internal Tool module roots. |
| PostgreSQL/NATS integration | Passed | Disposable PostgreSQL 17 outbox rollback/commit test and all six migration/runtime-role ownership checks passed; authenticated NATS 2.11.9 JetStream retry, deduplication, durability and cancellation test passed. Both containers were removed. |
| Annotation determinism | Passed | Two successive annotation generations produced the same overlay SHA-256: `480249c94efad7db5fd38252d1400a9f3c4de9deca15ff93bace6e6bd8deca60`. |
| Documentation and diff | Passed | `python3 scripts/backend/rules/documentation/check_layout.py` and `git diff --check`. |

The Foundation GORM copylock vet defect was corrected by constructing the invalid test statement without copying a synchronization-bearing `gorm.DB`. Full Platform vet now passes. No Phase 13 work was started.
