# Platform Service and Operation Refactor Inventory

Status: **in progress; the Services and Operations phase is not complete.** This inventory records the implemented batch and verified gaps; it is not a claim that every service file or operation has been reviewed.

Reviewed baseline: `0eff93af5db369b144cd1d7650cf0db281bf9bf2` on `refactor-next`.

## Inventory counts

| Service | Baseline Go files | Current Go files | Business resources | Current `operations/` directories |
|---|---:|---:|---:|---:|
| Foundation | 47 | 51 | 1 | 1 |
| Identity | 317 | 316 | 15 | 15 |
| Infrastructure | 22 | 27 | 3 | 3 |
| Integration | 70 | 72 | 3 | 3 |
| Audit | 54 | 55 | 6 | 6 |
| Registry | 19 | 40 | 5 | 5 |
| **Total** | **529** | **561** | **33** | **32** |

Current counts were taken from maintained Go files below each service's `internal/app/services/`. Audit's `helpers` and Registry's `helpers` are shared helper packages, not business resources. Current operation-directory counts are structural counts only and do not imply that each operation follows the target blueprint.

## Resource inventory and confirmed work

| Service | Resources | Implemented in this batch | Remaining confirmed work |
|---|---|---|---|
| Foundation | Person | Extracted Resolve into an operation with per-request flow and typed strategy. | Review and normalize the remaining Person operations, annotations and behavior tests. |
| Registry | Authorization, Capability, Project, Tenant, Workload | Replaced service-owned workflows with composed operations; Project lifecycle keeps tenant invalidation in the UnitOfWork; injected validators and preserved validation order. Authorization Verify uses a typed chain. | Complete operation/strategy and annotation review for every action; add a service-specific structure checker. |
| Infrastructure | EventStore, Messaging, ReplaySource | Extracted EventStore Enqueue stages and ReplaySource Published operation. | Review Messaging lifecycle/retry behavior and remaining operation contracts, cancellation, annotations and failure tests. |
| Integration | Connection, Mail, Provider | Connection no longer constructs repositories or retains GORM; SendSystemMail is an operation. Mail reconciliation receives its validator and a separate read-only snapshot adapter. | Review Provider, OAuth/Test/Watch and all Connection operations for consistent strategies, provider boundary ownership, annotations and failure tests. |
| Audit | Activity, Monitoring, ProjectActivity, Receipt, Replay, Storage | Injected Activity/Receipt validators and mappers; renamed Activity and Monitoring resource files; extracted Storage Inspect operation. | Review all Monitoring and Replay operations, event consumer behavior, annotations and service composition against the full blueprint. |
| Identity | Account, AccountRole, Approval, ApprovalPolicy, Authentication, Authorization, BootstrapAdmin, Capability, Credential, ProjectCatalog, RBACProvision, Registration, Registry, Role, Security | Extracted Credential Set/Replace/Verify; Account Get/Search authorization lives in operations; Account Create/Resend route guards and Account Update authorization/gate are operation-owned. Consolidated several resource-root contracts. | AccountRole, Approval, Authentication, Authorization, Registration, Role, ProjectCatalog, RBACProvision, ApprovalPolicy, BootstrapAdmin, Capability, Registry and Security still require operation-by-operation structural and behavior review. ProjectCatalog and RBACProvision still retain GORM-backed workflow implementations. |

## Composition and ownership changes

- Registry Project, Tenant, Workload, Capability and Authorization implementations now compose operation objects instead of keeping the moved workflows in their service facades.
- Foundation Person Resolve has an invocation-scoped flow; request state is not stored on the singleton service.
- Integration Connection is composed from injected entity repository interfaces and a Core UnitOfWork. Mail's database snapshot adapter is outside the service implementation.
- Audit Activity, Receipt and Storage composition injects existing validator/mapper/service dependencies.
- Identity Account's route policy and execution gate now execute at operation boundaries. Account read forwarding retains fail-closed behavior.
- No entity ownership changes were made. The existing dynamic 43-entity/43-repository checker remains enabled.

## Verification evidence

| Check | Result |
|---|---|
| `make backend-build` | Passed after annotation generation. |
| `make backend-test` | Passed across the backend. Database suites without configured DSNs are skipped by their existing test guards. |
| `make backend-lint` | Passed formatting, Platform import-boundary, Identity architecture and entity-repository checks. |
| All five `check-project-dependencies.sh` module runs | Passed for Core, Platform library, Platform project, School and Internal Tool. |
| `make school-backend-build` / `make school-backend-test` | Passed. |
| `make internal-backend-build` / `make internal-backend-test` | Passed. |
| `make platform-lib-test` | Passed. |
| Disposable PostgreSQL Registry schema test | Passed against a fresh `groovehub_registry_test` database. |
| Disposable PostgreSQL Identity RBAC suite | Passed against a fresh `groovehub_rbac_test` database. |
| Disposable PostgreSQL Audit storage inspection | Passed against a fresh `groovehub_rbac_test` database. |
| Disposable PostgreSQL Integration mail delivery | Passed against a fresh `groovehub_rbac_test` database. |
| `git diff --check` | Passed. |

The disposable PostgreSQL instance was removed after these tests. The `make` build/test/lint commands and all five module dependency checks were rerun after the Account operation changes.

## Remaining phase gates

1. Complete all 33 resource operation inventories, including strategy and chain coverage, annotation placement, and the obsolete implementations removed.
2. Finish the outstanding Identity workflows, especially Approval, Authentication, ProjectCatalog and RBACProvision. Remove ordinary workflow `*gorm.DB` ownership through typed repositories and UnitOfWork composition without changing locks, idempotency or outbox atomicity.
3. Review every Foundation, Infrastructure, Integration, Audit and Registry operation for consistent facade composition, dependency injection and meaningful strategy/chain use.
4. Add narrowly scoped positive/negative architecture fixtures for service composition, operation ownership, repository construction, direct persistence and cross-service imports.
5. Run focused behavior tests for the newly composed Account guard operations and remaining workflows.
6. Run `make school-backend-build`, `make school-backend-test`, `make internal-backend-build`, `make internal-backend-test` and `make platform-lib-test`.
7. Update this inventory with complete file-level findings and actual final evidence before closing the phase.
