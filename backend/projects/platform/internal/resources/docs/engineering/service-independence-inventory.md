# Platform service independence refactor status

## Authoritative follow-up — 2026-12-06

Reviewed checkout: `815506301f2d5c808806c4e6678dfa830b4b7cd0` (`refactor-next`). The worktree was clean before this follow-up. The baseline commit remains in history; no history or branch operations were performed.

This follow-up is **incomplete**. The previous inventory below describes an earlier staging baseline and must not be read as evidence that the current service-independence objective is complete.

### Verified changes in this follow-up

- Corrected the annotation route generator tests and fixtures to use the current `PlatformRoutes` service contract and route descriptors. The generator now reports an error for service controller `@Routes` declarations outside `public/`, `protected/`, or `restricted/` instead of reaching a registration-name panic. Launcher health probes use an explicit launcher discovery path and retain their separate route contract.
- Updated the Identity RBAC integration fixture to request schema setup through the Infrastructure operator registration rather than the runtime bootstrap API.
- Updated stale Audit and Registry migration fixtures to use public operator registrations. Updated the Registry runtime fixture to inspect the common `Runtime.Routes()` metadata.
- Added module archive path collision validation. The conflicting-case filesystem fixture now skips on case-insensitive filesystems, and a pure path-validation unit test covers the collision independently.

### Verification on this checkout

- `make backend-build`: passed before the follow-up changes; rerun is required after the final edits.
- Core annotation route generator tests: passed after the generator/fixture changes.
- Module Pack unit suite: passed after collision validation; the filesystem-specific archive test skips where `A.go` and `a.go` alias.
- Platform `go test -vet=off -overlay=.generated/overlay.json -run '^$' ./services/...`: the remaining compile blocker is `services/identity/internal/resources/tests/integration-test/lifecycle/lifecycle_test.go`, which uses removed Launcher gateway registration APIs (`RegisterHTTP`, `RegisterSessionResolution`, and `NewRegistryWorkloadVerifier`). Route and operator fixture API migrations reduced the compile failures, but this lifecycle suite still needs to be rewritten against the common runtime/gateway contract without weakening its security assertions.
- `make backend-test`: failed. Besides the Platform lifecycle fixture above and additional Integration test failures, Launcher tests import old package paths such as `launcher/internal/src/services/gateway/impl`. These are stale test package references and remain unresolved.
- The reviewed commit's recorded Platform command and independent project backend workflows failed. No final remote CI run is available for this uncommitted worktree.

### Remaining blockers confirmed by source inspection

- The service-specific route maps remain under `libs/platform/gateway/policies/` and workload strategies remain service-named under `libs/platform/gateway/workload/strategies/`. They are still consumed by Launcher gateway code. The required owner-service strategy migration and route-policy parity proof have not been completed. No maps were moved into Launcher.
- Launcher service wiring still builds Integration with Identity's invitation job reader. The Identity Foundation SQL boundary, Audit replay construction exception, foreign capability migration, database roles/schema grants, SQL ownership gate, and complete dependency graph gate remain outstanding.
- The Platform AST architecture check still has broad composition exceptions and does not enforce shared-library module graphs or SQL/capability ownership. Negative fixtures for the rejected Launcher policy relocation are not yet implemented.
- `make backend-lint` passed, but its existing checks do not cover the missing SQL/module-graph and route-policy ownership gates described in the authoritative plan. Full Platform tests, School/Internal Tool compatibility suites, independent module graph checks, and final CI checks remain outstanding.

### Database and security decisions

- No database role/schema-grant enforcement was added in this follow-up. Database isolation is therefore **not claimed**. The generic transactional outbox exception and actual transaction boundaries require a separate verified implementation and integration test.
- Existing generated route metadata is retained. The parallel legacy policy maps are still a source of service coupling and prevent claiming owner-only policy declarations or route-policy parity.

Baseline reviewed: `b0a17034405eb0a1cdf81899ae5188daa20c531e` on `refactor-next`.

This is a staging checkout that has not been deployed to production. The refactor updates existing pre-release sources directly; it does not include a production migration or a forward-migration plan. In particular, the Foundation capability change is applied to the existing Registry migration source so a fresh staging database receives it.

## Implemented in this working tree

- Added a generic Audit Activity envelope and event identifiers to `libs/core/events`.
- Foundation and Integration no longer import or call Audit. Both publish sanitized generic Audit Activity messages through their own Infrastructure accessors and transaction-bound event store.
- Added consumer-owned Infrastructure accessors for Foundation, Integration, Identity, and Audit, and provider-client accessors for Identity's Foundation, Integration, and Audit dependencies. Business call sites use those accessors.
- Added Identity's typed, fail-closed public permissions client. Audit now checks the already-registered `IDENTITY_AUDIT_VIEW` permission, preserving the existing grant identifier; Audit owns self-versus-tenant record filtering. Removed Identity's static Audit route policy.
- Replaced Identity's person matching with Foundation's public `ResolvePerson` operation and added the Foundation restricted controller route/capability.
- Replaced Identity's untyped system-mail payload with typed Integration request/receipt contracts and tenant-scoped forwarding.
- Kept Identity's operator mail reconciliation command functional and documented its replacement boundary: remove it when the Communication service client is available.
- Added bounded generic Audit payload validation, canonical JSON handling, deduplication material, and generic activity persistence.
- Removed Audit's typed legacy producer/client, DTOs, validators, projection, and service path. Audit now accepts the generic core Audit Activity event contract only.
- Added Registry's authenticated capability registration endpoint and client. A verified workload needs the explicit `registry.capability.register` platform grant; registrations are bound to their workload owner and do not create grants. Static initial capabilities stay ownerless.
- Routed Integration mailbox publishing through its Infrastructure accessor and added an AST import-boundary gate to `backend-lint`.
- Updated the relevant launch wiring and unit/integration fixtures for these boundaries.

## Verified boundaries and remaining work

- Foundation, Identity, and Integration application code has no direct `services/audit` imports. Registry capability registration is an explicit workload-owned boundary; capability registration and authorization grants remain separate operations.
- The mail reconciliation command remains an operator-only Identity workflow for now, with a TODO to replace it with the future Communication service client.
- School and Internal Tool were compatibility-checked only, as requested. Their application and service boundaries have not been refactored; that work is deferred.
- Identity's `bootstrapadmin` operator still reads and writes Foundation tables in its single bootstrap transaction (`services/identity/internal/app/services/bootstrapadmin/operations/provision/admin.go`). Removing that cross-schema operation requires an independently authorized Foundation provisioning call and a deliberate replacement for the existing atomic operator workflow; it is not silently claimed as independent.
- The import gate covers Platform service Go imports and permits only documented composition cases: the temporary Identity mail reconciliation flow and Audit's generic Infrastructure replay-source construction. Full SQL ownership enforcement and all-project dependency graph checks are not implemented.
- School and Internal Tool boundary migration is deferred; compatibility builds and tests pass.
- Existing provider-owned public clients still alias their own internal DTO/error packages in several contracts, following the current API convention. A full alias relocation is not included.

## Test evidence

- Baseline `make backend-build` passed. Baseline `make backend-test` had pre-existing launcher test compile issues and an Integration SQL mock mismatch; those fixtures were corrected as part of this work.
- After updating the stale Identity route-policy test, all Platform service and launcher tests passed in `make backend-test`. The repository-wide command still exits nonzero on the unrelated `libs/core/tools/modulepack` test `removes a partial archive when the module contains conflicting paths` (`edge_cases_test.go:38`).
- `make backend-build` passed after the refactor and generated annotation code.
- `go test -vet=off -overlay=.generated/overlay.json ./services/registry/...` passed, including capability registration authorization and validation tests.
- `go test -vet=off -overlay=.generated/overlay.json ./services/audit/...` passed.
- `make school-backend-build`, `make school-backend-test`, `make internal-backend-build`, and `make internal-backend-test` passed as compatibility checks. Their standalone Go module lock metadata was populated where needed to make the builds reproducible.
- `bash scripts/backend/check-identity-architecture.sh` passed after updating its expected operator command path to the current `rbacprovision` package.
- `bash scripts/backend/check-platform-architecture.sh` passed, including the documented command exceptions.
- The Registry schema integration test includes capability owner, idempotency, conflict, and atomic batch checks. It skips its PostgreSQL assertions unless `REGISTRY_TEST_DSN` points to the named disposable database.
- `make backend-test` ran the full backend suite. Platform service and launcher tests passed; the command exits nonzero on the unrelated existing Module Pack test `removes a partial archive when the module contains conflicting paths` at `backend/libs/core/tools/modulepack/internal/resources/tests/unit-test/operations/pack/edge_cases_test.go:38`.
- No staging deployment or production migration was run.
