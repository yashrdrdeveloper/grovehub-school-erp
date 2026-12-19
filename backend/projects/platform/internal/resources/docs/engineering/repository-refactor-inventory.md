# Platform Repository Refactoring Inventory

**Branch:** `refactor-next`
**Baseline:** `640286cdcb31e0100538029ef65cb1ac97a8deff`
**Entity-first repository phase:** **complete**

## Entity and repository inventory

The annotation scan discovers 43 active persisted entities and 43 matching entity-owned repository resources. There are no non-entity repository resource folders. The two migration-retained Identity tables `password_setup_mail` and `password_setup_tokens` have no current application persistence operation and intentionally have no entity or repository API.

| Service | Persisted entity resources | Count | Ownership result |
|---|---|---:|---|
| Foundation | `Contact`, `Person` | 2 | No repository ownership violation reported. |
| Identity | `Account`, `AccountRole`, `ApprovalDecision`, `ApprovalPolicy`, `ApprovalPolicyReceipt`, `ApprovalPolicyStep`, `ApprovalRequest`, `ApprovalRequestStep`, `Feature`, `Invitation`, `PasswordCredential`, `PasswordToken`, `Permission`, `ProjectPermissionProvisionReceipt`, `RegistrationReceipt`, `Role`, `RolePermission`, `RolePersona`, `Session`, `TenantFeature`, `TenantRBACProvisionReceipt` | 21 | Workflow coordination and policy now live in service operations; persistence methods are entity-owned. |
| Infrastructure | `Messaging` | 1 | Queue claim/lease/CAS/prune persistence remains owned by `Messaging`; service transaction tests are part of Infrastructure's own phase. |
| Integration | `Connection`, `ConnectionTest`, `MailDelivery`, `OAuthCredential`, `OAuthState`, `SystemMailSender`, `WebhookSubscription` | 7 | No repository ownership violation reported. |
| Audit | `Activity`, `EventReceipt`, `MutationReceipt`, `ProjectActivity`, `RejectedEvent`, `ReplayRun` | 6 | No repository ownership violation reported. |
| Registry | `Capability`, `Project`, `Tenant`, `Workload`, `WorkloadGrant`, `WorkloadKey` | 6 | Project repository persists only Project; service owns project disable and tenant session invalidation in one transaction. |

## Changes completed in this batch

- AccountRole replacement orchestration moved from `repository/accountrole/impl/replacement.go` into the existing replacement service operation. The operation now coordinates authority checks, target and candidate locks, eligibility and version revalidation, permission delegation, no-op detection, assignment writes, Account version CAS, and refreshed reads. AccountRole, Account, and Role repositories expose only their entity-owned persistence primitives.
- Role draft permission replacement, lifecycle checks, metadata state coordination, and permission helpers moved into service operations and service helpers. Role repository methods retain row locking and entity-local CAS/version updates; lifecycle eligibility, tenant permission ownership, feature checks, and assignment counts are coordinated by services.
- ApprovalRequest creation, step persistence, decisions, transition event recording, and execution event recording are composed by approval service operations. ApprovalRequest repository no longer constructs child repository implementations or owns event producers.
- Invitation audit/event preparation moved into registration service helpers. Invitation repository no longer imports an event producer or prepares audit payloads. Queue, claim, state transition, and corresponding event writes are coordinated in the existing transaction by service operations.
- Registry Project repository no longer constructs or depends on Tenant repository. Project status change and tenant session invalidation are coordinated by the Project service using a UnitOfWork. The disposable PostgreSQL Registry test now exercises this service boundary.
- BootstrapAdmin, ProjectCatalog, and RBAC Provision entity-specific reads use Account, AccountRole, Role, Permission, and receipt repositories. Services retain workflow decisions and transaction boundaries; entity repositories own their SQL.
- Approval assignment validation permits version snapshots for the current and proposed role union. The service revalidates the exact locked union, preserving stale-version detection for removed and newly assigned roles.
- The architecture checker dynamically matches entity/repository inventories, resolves entity names from entity declarations, detects aliased forbidden imports and entity SQL/GORM mutations, covers shared repository helpers, and rejects repository implementation composition and service persistence writes.
- Annotation generation, standard build/test commands, Air builds, and Platform dependency scans now serialize generated-overlay replacement against overlay consumption with `.backend-verification.lock`.
- Touched operation code uses existing Core `utils` predicates where they preserve the original behavior.

## Verification evidence

| Check | Result |
|---|---|
| Annotation generation | Passed as part of the standard build and test scripts. |
| `bash scripts/backend/build/platform.sh` | Passed; compiled the Platform command binary with the generated annotation overlay. |
| `bash scripts/backend/testing/run.sh ./...` | Passed across Platform, Core, and Platform library modules. |
| `make backend-lint` | Passed, including Platform boundaries, Identity consistency, and entity repository ownership. |
| `bash backend/deployment/check-platform-entity-repositories.sh` | Passed: 43 independently discovered persisted entities with 43 matching repositories. |
| `make backend-lint LINT_SCOPE=all` | Existing formatting debt: stops at `services/audit/internal/app/controller/helpers/restricted.go:17` because that maintained function signature is multiline. No Audit source was changed in this bounded phase. |
| Project dependency checks | Passed from Platform, School, Internal Tool, Core, and Platform library module roots. |
| Disposable PostgreSQL Identity RBAC regression | Passed against fresh PostgreSQL 17, including approval workflow, account-role replacement, invitation queue/delivery, rollback and outbox behavior. |
| Disposable PostgreSQL Registry constraints regression | Passed against fresh PostgreSQL 17, including Project disable and tenant session-generation invalidation through the service transaction. |
| Disposable PostgreSQL Integration mail delivery regression | Attempted separately; fails at the existing first reconciliation-page assertion in `services/integration/internal/resources/tests/integration-test/maildelivery/delivery_test.go:95`. This Integration behavior was not changed in this Repository phase. |
| `git diff --check` and gofmt check for changed Go files | Passed. |

The standard Platform test run has no PostgreSQL DSN and therefore skips database-backed suites. The two repository-boundary PostgreSQL regressions above were run separately with disposable databases and passed. The Integration mail delivery assertion and global formatter finding remain recorded technical debt outside this phase's ownership scope.

## Phase result

Entity-to-repository structure, repository ownership enforcement, the requested Identity workflow extractions, Registry project transaction boundary, and the remaining BootstrapAdmin/ProjectCatalog/RBAC Provision repository reads are complete. Build, standard tests, required lint, architecture checks, module dependency checks, and Identity/Registry PostgreSQL regression tests pass. No confirmed repository ownership violation remains in the enforced checker.
