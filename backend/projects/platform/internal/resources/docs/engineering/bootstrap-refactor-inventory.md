# Platform service bootstrap refactoring

## Construction and ownership

Each public service bootstrap exports typed aliases and references to internal constructors. Each internal bootstrap aliases the existing Platform Bootstrap contract. Its implementation supplies a typed Build function, validates dependencies, and composes the service-owned components. The Launcher retains responsibility for its database pools. No new shared lifecycle framework was introduced.

| Service | Construction and context | Runtime and workers | Operator |
| --- | --- | --- | --- |
| Foundation | Context-bounded schema checks | Worker-free, health supplied by Launcher database checks | Person client and migration composition |
| Registry | Context-checked construction | Worker-free, health supplied by Launcher database checks | Offline administrator initialization and migration |
| Infrastructure | Validated messaging configuration | Owned outbox dispatcher and NATS cleanup, provider health | Migration |
| Integration | Provider configuration loaded at the config boundary | Optional watch renewal, bounded shutdown | Integration-role mail client and migration |
| Identity | Validated configuration and context-bounded schema checks | Invitation delivery and tenant reconciliation, bounded shutdown | Administrator, mail reconciliation, RBAC and migration |
| Audit | Context-aware schema checks and permission registration before routes | Consumer and health probe, bounded shutdown and monitor cleanup | Replay, storage and separate Audit migration |

Generic worker lifecycle management is implemented once in `libs/platform/bootstrap/internal/src/operations/workers`. Audit, Identity, Infrastructure and Integration retain their own task construction and service-specific monitoring. Start guards duplicate launches and rejects starts after close. Close cancels workers, joins them within the caller's context and runs each service's resource release once. Optional Integration providers remain optional.

Route aliases live in the respective route packages and preserve the existing access metadata and verifier callbacks. Service-owned security components perform authorization and proof verification. Audit permission registration completes before route construction. Foundation continues to use Infrastructure-owned event delivery.

## Relocations and boundaries

- The six redundant internal bootstrap implementation entrypoint files were removed. Construction uses the generic Platform registration. Foundation and Identity use bootstrap.go in place of build.go.
- Registry administrator initialization moved from internal/app/bootstrap/administrator to internal/app/strategies/command/bootstrapadmin/initialization. Workload locking and counting live in the workload repository, with existing key and grant repositories used in the same transaction. Initialization checks the database owner and remains an offline command.
- Identity RBAC provisioning runtime moved from internal/app/bootstrap/rbacprovision to its command package. Audit replay composition moved to the Audit replay command helpers.
- Identity runtime configuration validation moved to config/impl. Integration provider loading moved to config/impl. Integration public operator and accessor construction moved to internal bootstrap composition.
- Audit schema repository checks accept the caller context. Workload authorization and proof handling moved to service-owned security components for Foundation, Identity, Integration and Audit.
- The existing Identity operator factory receives a context-bound database session for Foundation schema verification. Existing public factory signatures remain compatible with Launcher.
- The existing architecture checker verifies public bootstrap exports and rejects business imports of service bootstrap packages. The Identity checker now recognizes the standardized bootstrap.go and rejects obsolete build.go.

## Phase 11 closure

Identity resource composition moved from bootstrap/{account,accountrole,approval,authentication,authorization,capability,registration,registry,role} to bootstrap/impl/services with the same resource names. The readiness package was deleted after moving its context-aware schema check to impl/health.go and its declarations to constants/schema.go. The old empty workers, rbacprovision and Registry administrator bootstrap directories were removed. Identity reconciliation and invitation construction now reside in impl.

Registry constructs repositories, validators, mappers, services and controllers once in their respective composition files. Infrastructure constructs NATS in adapter.go and injects the messaging contract into service composition. Integration separates accessors, adapters, validators, mappers, repositories, services, runtime and client composition. Audit worker construction moved out of helpers. Foundation and Audit service composition filenames now use service.go.

NATS construction uses a context-aware dialer and a bounded connection timeout. The synchronous NATS/Watermill handshake has no context API, so cancellation during that handshake is observed after it completes or times out. Successfully acquired publishers are closed on subsequent failure. Reconnection is independent of the construction context.

Required worker readiness now requires startup and rejects canceled parent contexts. Optional workers remain optional. Unexpected termination, repeated calls, bounded shutdown and concurrent operations are covered by shared lifecycle tests. Deferred Identity resolution remains lazy and rejects typed nils. Integration mail validation runs before provider dispatch for generic and system mail.

Phase 12 consolidated worker lifecycle management, implemented explicit Launcher deferred binding and startup orchestration, and removed the CMD forwarding layers. Service-owned tasks remain with their services.

## Closure evidence

| Remaining gap | Previous status | Final status | Evidence |
| --- | --- | --- | --- |
| Identity composition | Incomplete | Complete | Resource constructors under impl/services; schema and workers owned by impl |
| Registry decomposition | Incomplete | Complete | Separate repository, validator, mapper, service and controller composition |
| Infrastructure separation | Incomplete | Complete | Context-aware adapter construction and separate runtime |
| Integration separation | Incomplete | Complete | Separate accessors, adapters, controllers and runtime |
| Foundation consistency | Minor gaps | Complete | Service composition reviewed and named service.go |
| Audit consistency | Minor gaps | Complete | Worker construction in impl; schema and permission boundaries retained |
| Worker readiness | Incomplete | Complete | Four service lifecycle race suites passed |
| Deferred dependency safety | Unverified | Complete | Missing and typed-nil resolver denial tests passed |
| Adapter cleanup | Partial | Complete | Neutral watcher naming and mail dispatch rejection tests passed |
| Architecture enforcement | Partial | Complete | Bootstrap directory and foreign-import checks and self-tests passed |
| Compilation | Unverified | Complete | Backend, School and Internal Tool builds passed |
| Operator coverage | 100% | Complete | 476/476 statements passed |

Intentional layout choices retain the Identity composition coordinator in impl/service.go because it shares private repository and service graphs with the other composition files. Infrastructure event-store composition lives in impl/store.go. Integration combines mail client and controller construction in impl/client.go.

## Final bootstrap trees

The following paths are relative to each service. Public bootstrap packages contain only bootstrap.go.

### audit

```text
bootstrap/
  constants/
    errors.go
    keys.go
    logging.go
    runtime.go
    schema.go
  contracts/
    schema.go
  helpers/
    dependencies.go
    schema.go
  impl/
    bootstrap.go
    client.go
    consumer.go
    health.go
    operator.go
    permissions.go
    repository.go
    routes.go
    runtime.go
    service.go
    worker.go
  bootstrap.go
  dependencies.go
```

### foundation

```text
bootstrap/
  constants/
    bootstrap.go
    errors.go
  contracts/
    schema.go
  helpers/
    dependencies.go
    schema.go
  impl/
    bootstrap.go
    client.go
    events.go
    operator.go
    repository.go
    routes.go
    runtime.go
    service.go
  bootstrap.go
  dependencies.go
```

### identity

```text
bootstrap/
  constants/
    bootstrap.go
    dependencies.go
    schema.go
  helpers/
    dependencies.go
  impl/
    services/
      account/
        account.go
      accountrole/
        accountrole.go
      approval/
        approval.go
        executor.go
        read.go
      authentication/
        authentication.go
      authorization/
        authorization.go
      capability/
        capability.go
      registration/
        registration.go
      registry/
        registry.go
      role/
        role.go
    accessor.go
    bootstrap.go
    client.go
    controller.go
    events.go
    health.go
    invitation_worker.go
    operator.go
    repository.go
    routes.go
    runtime.go
    service.go
    worker.go
  bootstrap.go
  dependencies.go
```

### infrastructure

```text
bootstrap/
  constants/
    workers.go
  impl/
    adapter.go
    bootstrap.go
    client.go
    events.go
    operator.go
    repository.go
    runtime.go
    service.go
    store.go
    worker.go
  bootstrap.go
  dependencies.go
```

### integration

```text
bootstrap/
  constants/
    database.go
    workers.go
  helpers/
    workers_renewal.go
  impl/
    accessor.go
    adapter.go
    bootstrap.go
    client.go
    controller.go
    events.go
    mapper.go
    operator.go
    repository.go
    routes.go
    runtime.go
    service.go
    validator.go
    worker.go
  bootstrap.go
  dependencies.go
```

### registry

```text
bootstrap/
  constants/
    service.go
  impl/
    bootstrap.go
    client.go
    controller.go
    mapper.go
    operator.go
    repository.go
    runtime.go
    service.go
    validator.go
  bootstrap.go
  dependencies.go
```

## Verification

- Annotation generation passed twice with identical overlay SHA-256 8dfea1ac9a121d4898e5577bffce24719a88a2eacf5e5b376a917a79fe800677.
- make backend-build, make backend-test, make backend-lint passed.
- make school-backend-build, make school-backend-test, make internal-backend-build and make internal-backend-test passed.
- go vet with the generated overlay passed for all six bootstrap trees. Worker helper tests passed with go test -race for Audit, Identity, Infrastructure and Integration.
- Platform architecture, Identity architecture, entity ownership (43 entities), documentation layout and module dependency checks for Platform, Core, Platform libraries, School and Internal Tool passed.
- make unit-coverage package=cmd passed. python3 scripts/testing/coverage/platform_operator.py passed at 476/476 statements (100%). The removed unreachable database-access error branch reduced the previous total.
- Disposable PostgreSQL 17 tests passed for Registry, Identity RBAC, Integration mail delivery and Audit. All migrations, runtime role grants and scripts/backend/rules/database/check_runtime_roles.sql passed. The disposable container was removed.
- Authenticated NATS JetStream integration test passed on a disposable broker, including retry, deduplication, durability and cancellation. The container was removed.
- git diff --check passed.

Phase 11 verification above is retained as historical evidence for that phase. Phase 12 implementation and verification are recorded in `launcher-refactor-inventory.md`.
