# Platform service independence refactor status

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
