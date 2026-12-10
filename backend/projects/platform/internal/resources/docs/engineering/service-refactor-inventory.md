# Platform Service and Operation Refactor Inventory

Status: **in progress; the Services and Operations phase is not complete.** This inventory records the implemented batch and verified gaps; it is not a claim that every service file or operation has been reviewed.

Reviewed baseline: `6bc8134fd7f61f17a7bd332d4d983331a4515284` on `refactor-next`.

## Inventory counts

| Service | Baseline Go files | Current Go files | Business resources | Current `operations/` directories |
|---|---:|---:|---:|---:|
| Foundation | 47 | 51 | 1 | 6 |
| Identity | 317 | 315 | 15 | 60 |
| Infrastructure | 22 | 27 | 3 | 6 |
| Integration | 70 | 72 | 3 | 12 |
| Audit | 54 | 55 | 6 | 8 |
| Registry | 19 | 70 | 5 | 17 |
| **Total** | **529** | **590** | **33** | **109** |

Go counts are maintained files below each service's `internal/app/services/`. Audit's `helpers` and Registry's `helpers` are shared helper packages, not business resources. Operation counts include only direct operation folders under each resource's `operations/`; counts are structural and do not imply that every operation follows the target blueprint.

## Resource inventory and confirmed work

| Service | Resources | Implemented in this batch | Remaining confirmed work |
|---|---|---|---|
| Foundation | Person | Extracted Resolve into an operation with per-request flow and typed strategy. | Review and normalize the remaining Person operations, annotations and behavior tests. |
| Registry | Authorization, Capability, Project, Tenant, Workload | Added typed Core pipeline stages for Capability Register/ProvisionBootstrap, Project Create/ChangeStatus, Tenant Create/ChangeStatus, and Workload Create/ChangeStatus/CreateGrant/RegisterKey. Project status and Tenant session invalidation remain atomic in the existing UnitOfWork. Authorization Verify retains its typed chain. Simple reads and revokes remain direct operations. | Review all 17 operation annotations and failure behavior. Six operations remain simple; verify each is genuinely trivial. |
| Infrastructure | EventStore, Messaging, ReplaySource | Extracted EventStore Enqueue stages and ReplaySource Published operation. | Review Messaging lifecycle/retry behavior and remaining operation contracts, cancellation, annotations and failure tests. |
| Integration | Connection, Mail, Provider | Connection no longer constructs repositories or retains GORM; SendSystemMail is an operation. Mail reconciliation receives its validator and a separate read-only snapshot adapter. | Review Provider, OAuth/Test/Watch and all Connection operations for consistent strategies, provider boundary ownership, annotations and failure tests. |
| Audit | Activity, Monitoring, ProjectActivity, Receipt, Replay, Storage | Injected Activity/Receipt validators and mappers; renamed Activity and Monitoring resource files; extracted Storage Inspect operation. | Review all Monitoring and Replay operations, event consumer behavior, annotations and service composition against the full blueprint. |
| Identity | Account, AccountRole, Approval, ApprovalPolicy, Authentication, Authorization, BootstrapAdmin, Capability, Credential, ProjectCatalog, RBACProvision, Registration, Registry, Role, Security | In addition to prior work, AccountRole Replace now runs typed authorization-guarded stages for lock/load/validate/delegation/idempotency/persist/version/refresh. Account Search's pipeline coordinator now lives in its operation root; its duplicate `impl` wrapper package was removed while strategy stages remain. Approval Create's extra chain implementation layer was consolidated into its operation implementation. Authentication Login was moved to `operations/login`; several mismatched operation roots and helper placements were corrected. | Approval Decision/Execute/Cancel/Read/Transition, remaining Authentication operations, Role, Registration, Credential, Account, BootstrapAdmin and cross-resource structures still need review/consolidation. ProjectCatalog and RBACProvision retain GORM-backed workflow implementations and do not meet the requested UnitOfWork/typed repository boundary. Their operation and strategy decomposition is not complete. |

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
| Platform architecture checker operation-root rule | Passed across all 109 direct operation folders; checker now rejects missing, misnamed or extra root Go entries and self-checks valid/invalid examples. |
| `make backend-build` / `make backend-test` (this batch) | Passed. Backend tests included Identity RBAC unit/integration packages; database suites without their explicit disposable DSN remained skipped. |
| All five `check-project-dependencies.sh` module runs | Passed for Core, Platform library, Platform project, School and Internal Tool. |
| `make school-backend-build` / `make school-backend-test` | Passed. |
| `make internal-backend-build` / `make internal-backend-test` | Passed. |
| `make platform-lib-test` | Passed. |
| Disposable PostgreSQL Registry schema test | Passed against a fresh `groovehub_registry_test` database. |
| Disposable PostgreSQL Identity RBAC suite | Passed against a fresh `groovehub_rbac_test` database. |
| Disposable PostgreSQL Integration mail delivery | Passed against a fresh `groovehub_rbac_test` database. |
| Disposable PostgreSQL Audit activity suite | Failed: `TestAuditProjectionAndPersistence` reports `audit identity conflict` on a logical replay with the same AuditID. The immutability and project-activity tests passed in that run. This is a confirmed existing behavior gap requiring investigation before final phase closure. |
| `git diff --check` | Passed. |

The disposable PostgreSQL instance was removed after these tests. School and Internal Tool build/test targets and Platform library tests also passed in this batch. All five module dependency checks passed for Core, Platform library, Platform project, School and Internal Tool. The initial Audit/Mail attempts with differently named databases were rejected by their safety guards; the suites were rerun with their required disposable database name. Audit still has the failure recorded above.

## Remaining phase gates

1. Complete all 33 resource operation inventories, including strategy and chain coverage, annotation placement, and obsolete implementations removed. The 109 operation folders are counted above, but detailed findings are still incomplete.
2. Finish outstanding Identity workflows, especially Approval, Authentication, ProjectCatalog and RBACProvision. Remove ordinary workflow `*gorm.DB` ownership through typed repositories and UnitOfWork composition without changing locks, idempotency or outbox atomicity.
3. Review every Foundation, Infrastructure, Integration and Audit operation for consistent facade composition, provider capability boundaries, diagnostics and meaningful strategy/chain use. Resolve the failing Audit logical-replay database regression.
4. Extend architecture enforcement with positive/negative fixtures for service composition, repository construction, direct persistence and cross-service accessors. The existing Platform checker now validates the one correctly named root file in each operation folder, but the remaining requested service-boundary regression fixtures are not implemented.
5. Complete the Registry operation-level annotation and behavior review; preserve the now-tested Project/Tenant atomicity and simple read/revoke operations where justified.
6. The standard build, test, lint, dependency, School/Internal Tool and Platform library checks passed in this batch. Rerun them after resolving the remaining implementation and Audit database regression, then update this inventory with complete file-level findings before closing the phase.
