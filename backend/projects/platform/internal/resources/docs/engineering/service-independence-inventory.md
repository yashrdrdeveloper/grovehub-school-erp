# Platform service independence status

Updated on 2026-12-06 for the `refactor-next` worktree at `3f418d91f`.

This inventory distinguishes completed source changes from the remaining acceptance gaps. No history or branch operations were performed.

## Completed in this follow-up

- Removed the service-owned route policy maps and service-named workload strategies from `libs/platform/gateway`. Services now bind verifier and identity-proof callbacks to their own route descriptors. Launcher collects and validates route metadata generically.
- Removed Launcher’s route-policy/workload registry construction. Launcher only composes service bootstraps, injects typed dependencies, registers route descriptors, and controls lifecycle.
- Added generic capability collection from route metadata and trusted Registry bootstrap provisioning. Registry’s migration history no longer seeds capabilities owned by other services; registration does not grant workloads access.
- Added Identity annotations for protected authorization requirements and removed the generator’s Identity-specific protected-route branch.
- Added Integration and Identity Registry accessors for authorization and authoritative tenant state.
- Removed Integration’s runtime requirement for Identity invitation job repositories. Integration’s own runtime can report receipt state without loading Identity. Identity’s reconciliation adapter is now in its Integration accessor.
- Replaced Identity bootstrap-admin SQL against `foundation.*` with Foundation-owned Person resolution through the Foundation client. Identity preflights and rechecks Identity state around that recoverable external operation and writes only Identity tables.
- Injected Infrastructure’s replay-source factory through operator composition; Audit replay command code consumes Audit’s Infrastructure accessor contract and no longer imports Infrastructure’s service root.
- Added SQL ownership scanning for service Go SQL literals and service migrations, shared-library module graph checks, a relocated-policy negative fixture, and a foreign-schema SQL negative fixture.
- Audit uses an independently opened database pool. If `AUDIT_DATABASE_URL` is absent it opens a separate pool using `DATABASE_URL`; it no longer borrows the business GORM pool.
- Removed Launcher tests for deleted Launcher-owned gateway APIs and migrated the generic route-composition fixture to an unknown service runtime.

## Remaining acceptance gaps

- Identity’s mail reconciliation operator still composes `integration.NewMailReconciliationClient` and retains one narrow architecture-check exception. Integration’s runtime no longer depends on Identity, but the reconciliation decision and output have not yet moved fully into Identity over a typed Integration receipt client.
- Identity’s permission catalog still defines the existing Audit permission and feature alongside Identity-owned entries. Audit owns the route requirement and identifier constant, but generic permission-definition registration from Audit into Identity is not implemented.
- Database schema roles and `GRANT`/default-privilege setup are not implemented or tested. The separate Audit pool can still use the same database credentials when `AUDIT_DATABASE_URL` is omitted. No schema-level isolation claim is made.
- PostgreSQL-backed owner-boundary checks require disposable database URLs. They were not run in this worktree.
- The old cross-project live lifecycle scenario was replaced with a generic unknown-owner route-composition test because its Launcher API assumptions were removed. School and Internal Tool build/test compatibility checks pass, but their live cross-project lifecycle was not exercised here.
- The architecture checker rejects a relocated `identityPolicies()` map, but a complete route-by-route policy parity inventory/test against the pre-refactor gateway behavior has not been captured. The negative fixture proves rejection of the centralized-map regression; it does not alone prove every route retained its former security metadata.

## Verification

- `make backend-build` — passed.
- `make backend-test` — passed after updating stale Launcher and bootstrap fixtures.
- `make backend-lint` — passed, including Platform and Identity architecture checks.
- `make school-backend-build`, `make school-backend-test`, `make internal-backend-build`, and `make internal-backend-test` — passed.
- `bash scripts/backend/check-platform-architecture.sh` — passed with the single documented Identity mail-reconciliation exception.
- `bash scripts/backend/check-identity-architecture.sh` — passed.
