# Platform service independence status

Updated on 2026-12-07 for the `refactor-next` worktree at `efb957e9b` plus the uncommitted implementation changes below. No branch or history operations were performed.

## Completed in this implementation

- Corrected the shared-module dependency gate: Core can use only Core, Platform can use Platform and Core, and neither shared module may import a service or project. The checker also rejects service policy maps in Launcher/shared gateway code and Audit permission definitions in Identity.
- Removed the service-specific policy tables and workload strategies from shared Platform Gateway. Each service now supplies generated route metadata and its own verifier through the generic Gateway contracts; Launcher collects routes and capabilities, injects dependencies and manages lifecycle only.
- Restored the previous service route security behavior against the `8155063` Gateway baseline. Foundation's six person operations remain internal PLATFORM workloads. Identity keeps PROJECT-scoped pre-session routes, TENANT-scoped delegated actor routes, proof adapters and restricted compatibility paths. Integration owns tenant delegation and principal adaptation, the internal PLATFORM catalog, project-bound OAuth callbacks, provider-verified Gmail pushes and PLATFORM reconciliation. Audit owns tenant-delegated search, permission checks and its restricted compatibility route; project activity and receipt routes remain internal and scoped. Service descriptors retain actor, CSRF, capability, target-scope, workload, proof, exposure and rate-limit metadata.
- Restored School's `/audit/restricted/search` and Integration's `/integrations/restricted/...` contracts as service-owned aliases. Audit verifies Identity proofs and current tenant sessions through its Identity accessor. Integration rejects malformed callback, actor, catalog, reconciliation and webhook requests before invoking handlers. Provider discovery is internal; provider details require delegated actor authorization.
- Added generic Gateway coverage for protected actor, CSRF, authorization, restricted workload admission and internal-route exposure, plus live School requests through the actual Platform Gateway.
- Added generic Identity permission registration through a typed Identity accessor consumed by Audit. Audit now owns `AUDIT_ACTIVITY_MANAGEMENT` and `AUDIT_ACTIVITY_VIEW`; Identity stores generic module definitions inactive and does not grant them. An Identity migration renames legacy rows in place so role links and tenant entitlements retain their IDs.
- Moved invitation reconciliation merge/classification and operator report decisions into Identity. Integration now returns only its own delivery receipts; Identity consumes the typed Integration mail client through `accessor/integration`. The direct Integration implementation import and temporary architecture exception are removed.
- Kept generic Launcher composition with one least-privilege pool per service. Each URL is service-specific, each login must match `grovehub_<service>_runtime`, and Launcher rejects pools that do not identify the same PostgreSQL database/server so outbox writes stay transaction-bound. Integration's Identity verifier is a deferred typed accessor to resolve the composition cycle without moving service logic into Launcher.
- Added schema/table owner roles, runtime DML grants, migration-user default privileges, and INSERT-only Infrastructure outbox grants for Foundation, Identity and Integration. Added a checker for owner separation, role attributes, schema/table access and foreign-table privileges. CI provisions the logins, migrates with the migration login, and runs both SQL scripts.
- Registry's capability catalog remains generic; service-owned route descriptors provide capability definitions at composition time. Registry migrations no longer define foreign service capabilities. Foreign SQL access, direct foreign implementation imports and service-specific shared-library policy imports are blocked by the architecture checks.
- Preserved existing transactional outbox producers/consumers; verified that a producer role's rollback removes its pending record and a committed record is visible to Infrastructure delivery.

## Modified files

- `.github/workflows/backend-annotations.yml`
- `backend/libs/platform/gateway/internal/resources/tests/unit-test/gateway_test.go`
- `backend/projects/platform/services/integration/internal/app/accessor/identity/...`
- `backend/projects/platform/services/integration/internal/app/bootstrap/impl/bootstrap.go`
- `backend/projects/platform/services/integration/internal/app/controller/{connection,provider}/...`
- `backend/projects/platform/services/integration/internal/app/routes/http.go`
- `backend/projects/platform/services/audit/internal/app/{accessor/identity,bootstrap/impl}/...`
- `backend/projects/platform/services/identity/internal/resources/tests/integration-test/lifecycle/lifecycle_test.go`
- `backend/projects/platform/launcher/internal/resources/tests/unit-test/bootstrap/impl/database_test.go`
- `backend/projects/platform/launcher/internal/resources/tests/unit-test/launcher_test.go`
- `backend/projects/platform/launcher/internal/src/bootstrap/{dependencies.go,impl/build.go,impl/database.go,impl/dependencies.go,impl/services.go}`
- `backend/projects/platform/launcher/internal/src/operations/command/bootstrap/bootstrap.go`
- `backend/projects/platform/services/audit/internal/app/{accessor/identity,bootstrap,constants/authorization}/...`
- `backend/projects/platform/services/audit/internal/resources/tests/{integration-test/activity,unit-test/services/activity/impl}/...`
- `backend/projects/platform/services/identity/bootstrap/bootstrap.go`
- `backend/projects/platform/services/identity/client/permissions/permissions.go`
- `backend/projects/platform/services/identity/internal/app/{accessor/integration,bootstrap,client/permissions/impl,constants/authorization,helpers/authorization,services/registry}/...`
- `backend/projects/platform/services/identity/internal/resources/migrations/202612060001_audit_permission_ownership.sql`
- Identity permission, Registry, mail reconciliation and bootstrap tests/docs
- Integration mail client, DTO, bootstrap, receipt reconciliation, tests/docs and `main.go`
- School workload transport and allowlist for current Identity route tiers and browser Origin
- `scripts/backend/check-platform-architecture.go`
- `scripts/backend/grant-platform-runtime-roles.sql`
- `scripts/backend/check-platform-runtime-roles.sql`

## Verification results

- `make backend-build` — passed with regenerated annotations and platform executable compilation.
- `make backend-lint` — passed.
- `make backend-test` — passed, including maintained Platform unit/integration packages and Gateway security tests.
- `bash scripts/backend/check-platform-architecture.sh` — passed.
- `bash scripts/backend/check-identity-architecture.sh` — passed.
- `make school-backend-build`, `make school-backend-test`, `make internal-backend-build`, and `make internal-backend-test` — passed.
- `make school-backend-build`, `make school-backend-test`, `make internal-backend-build`, and `make internal-backend-test` — passed.
- `TestCrossProjectSchoolLifecycle` — passed against fresh disposable Platform, School and Internal Tool PostgreSQL databases and separately built School/Internal Tool executables. It exercises login, Identity proof forwarding, Audit permission search, Integration actor delegation, cross-tenant denial, coordinated tenant disable, session-generation invalidation, receipt retry and replay.
- Identity PostgreSQL RBAC integration suite — passed against a fresh disposable database.
- All six Platform migrations applied on a fresh disposable database; `grant-platform-runtime-roles.sql` and `check-platform-runtime-roles.sql` both passed. Transactional outbox rollback/commit visibility was verified with the least-privilege roles.

## Deferred coverage

- The separate 100% operator coverage gate remains deferred as allowed by the plan. Compilation, architecture enforcement, behavior and the requested test suites pass.
- Audit permission registration uses the trusted in-process Identity registrar supplied by Launcher composition. Identity constrains registrations to the caller module's namespace, stores new definitions inactive, and grants no permissions. The live lifecycle verifies Audit's user authorization through the registered permission and does not require a separate network registration endpoint.

## Readiness

Ready to close the service-independence phase. No helpers refactoring was started; that remains a separate task.
