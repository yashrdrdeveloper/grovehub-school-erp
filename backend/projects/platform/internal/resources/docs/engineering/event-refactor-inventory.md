# Platform Event Refactoring Inventory

## Scope and baseline

Reviewed baseline: `1fc9e77cd970797180a188741a9ae03de374a986`.

This inventory covers Foundation, Identity, Integration, Audit, Infrastructure and Registry event paths. The working tree includes the ongoing Phase 9 refactor; it is not merged into `develop`.

## Current ownership

| Service | Producers / consumers | Payload and operation ownership | Status |
|---|---|---|---|
| Foundation | `events/producers/person` | Person event schema in `dto/person/events.go`; `operations/changed` builds the event through the Core pipeline. Its transaction-aware store adapter is colocated in the sole `impl/changed.go`. | Implemented; focused transaction test and real PostgreSQL outbox rollback/commit test pass. |
| Identity | Account, AccountMetadata, Approval, Audit, Authentication, Registration, Resource and RoleMetadata producers. Invitation has no producer. | Resource payloads and snapshots are in `dto/account`, `dto/approval`, `dto/registration`, `dto/role`, and `dto/invitation`. Complex resource producers delegate to operation contracts. Generic audit recording and event projection use separate `record` and `project` operations and a shared outbox helper. Invitation delivery policy and redaction remain source-service-owned. | Implemented; RBAC integration package compiles and passes when its PostgreSQL DSN is absent (database tests skip). |
| Integration | `events/producers/connection`, with mailbox and activity operations. | Mailbox event schema is in `dto/connection/events.go`. Connection activity recording is an outbox operation. Gmail mailbox notification is immediate; provider callback retries remain the delivery retry mechanism. | Implemented; event operation and connection service unit tests pass. |
| Audit | `events/consumers/activity` | Consumer delegates to the process operation. Envelope decoding uses the injected event validator; Activity field mapping uses the existing Activity mapper; deterministic identity/hash remain in the process helper. Replay uses the same projection and delivery checks. Activity and receipt are written in one UnitOfWork. | Implemented; consumer, mapper, validator and replay tests pass, including PostgreSQL integration. |
| Infrastructure | Generic event store, messaging service, dispatch, consume and replay-source services; no business event producer/consumer packages. | Infrastructure owns generic transactional outbox persistence and broker delivery. JetStream consumers bind to persisted durable consumers so shutdown preserves their acknowledged offset. | Implemented; unit checks plus PostgreSQL outbox and real NATS JetStream integration tests pass. |
| Registry | No dedicated producer or consumer layer. | No existing event use case required a Registry event package. | No speculative event package added. |

## Wire events and identities

| Owner | Topic | Event type(s) | Notes |
|---|---|---|---|
| Foundation | `foundation_person_changed` | `foundation.person.changed.v1` | Person payload remains compatible; transaction context is preserved. |
| Identity | `identity_account_changed` | `identity.account.changed.v1` | Event DTO is generated from the DTO annotation. |
| Identity | `identity_account_metadata_changed` | `identity.account.metadata.changed.v1` | Account metadata transition. |
| Identity | `identity_account_registration_changed` | `identity.account.registration.changed.v1` | Caller-supplied registration event ID and timestamp are retained. |
| Identity | `identity_approval_changed` | `identity.approval.changed.v1` | Requester, actor, payload hash and occurrence semantics remain distinct. |
| Identity | `identity_role_changed`, `identity_account_authority_changed` | `identity.role.changed.v1`, `identity.account.authority.changed.v1` | Resource transitions remain typed and source-owned. |
| Identity | `identity_role_metadata_changed` | `identity.role.metadata.changed.v1` | Version and transition constraints remain enforced. |
| Identity | `identity_invitation_delivery_changed` | `identity.invitation.delivery.changed.v1` | Sanitized delivery payload is owned by the Invitation DTO; no schema-only producer remains. |
| Integration | `integration_mailbox_changed` | `integration.mailbox.changed.v1` | Immediate provider notification hint; metadata uses Core event keys. |
| Audit | `audit_activity` | `audit.activity.occurred.v1` | Generic activity envelope; deterministic logical identity remains independent of broker delivery ID. |

Event schema version, aggregate version, delivery ID, occurrence identity and correlation/causation IDs remain separate values. No wire version changes were made in this phase.

## Implemented gaps

| Service | Gap | Status | Source evidence | Verification |
|---|---|---|---|---|
| Foundation | Event schema and executable pipeline were located in operation-root files; producer owned the full workflow. | Fixed | `dto/person/events.go`; `events/producers/person/operations/changed/impl/changed.go` contains the operation and private transaction-aware store adapter. | Foundation transaction unit test; real PostgreSQL outbox rollback/commit test. |
| Identity | Payloads and snapshots were coupled to producer operation packages; audit producer combined record/project execution; Invitation contained a schema-only producer. | Fixed | DTO event files and `events/producers/audit/{operations/record,operations/project}`; Invitation delivery DTO. | Backend build/test; Identity RBAC package test. |
| Integration | Mailbox payload/pipeline lived under operations and connection activity event execution lived in service helpers. | Fixed | `dto/connection/events.go`; mailbox and activity producer operations; composite producer interface. | Backend build/test; activity operation and connection service tests. |
| Audit | Generic consumer contract used generic naming, consumer built workflow details, global validator construction and a parallel projection package were present. | Fixed | `events/consumers/activity/{activity.go,impl/activity.go,operations/process}`; `validators/events`; Activity mapper injection; deterministic identity helper under `operations/process/helpers`. | Audit consumer, mapper, validator and replay tests; disposable PostgreSQL integration. |
| Platform enforcement | Event resource/operation implementation layout, DTO placement, event-root packages and vendor broker imports needed strict checks. | Fixed | `scripts/backend/check-platform-architecture.go:eventArchitectureViolations`, filesystem fixtures and AST source fixtures. | `bash scripts/backend/check-platform-architecture.sh` passed. |
| Infrastructure | Generic event infrastructure needed durable-consumer and transactional outbox verification. | Fixed | `services/infrastructure/internal/app/externalService/messaging/nats/adapters/messaging.go`; event store ownership binding and outbox service. | PostgreSQL outbox atomicity and ownership test; NATS 2.11.9 JetStream publish/consume suite. |
| Registry | No event package existed. | Intentional | Registry service event directories are absent. | Architecture check passed; no current event use case found. |

## Consumer guarantees

- Audit validates the decoded envelope and delivery metadata independently; payload fields do not establish trusted tenant/project ownership.
- Event type, source, project, tenant, scope, event ID and producer-source metadata must match canonical values.
- Audit derives deterministic `AuditID` and `SemanticHash` from the existing canonical identity inputs. Source event identity remains separate from logical audit identity.
- Activity and event receipt persistence run in the same UnitOfWork. Processing errors return retry; accepted is returned only after persistence succeeds.
- Replay applies the same event projection and delivery verification as the consumer.
- Invalid events are rejected through the existing rejection repository. Raw payload retention and rejection fingerprints were not changed.

## Intentional specialized paths

- Identity Authentication uses an immediate audit recording operation because it records authentication outcomes within the calling transaction; it does not introduce another event schema.
- Integration mailbox notifications are external provider push hints. The provider callback is retried if publication fails, so they do not use the durable mutation outbox.
- Infrastructure remains generic and owns broker acknowledgment, dispatch and outbox behavior. Audit, Identity and Integration own their respective event policies.
- Registry has no event producer/consumer requirement in current behavior.

## Phase 9.1 closure evidence

| ID | Gap | Status | Source evidence | Test evidence |
|---|---|---|---|---|
| E01 | Foundation transactional store implementation layout | Fixed | Private transaction-aware decorator consolidated in `foundation/.../operations/changed/impl/changed.go`; no `impl/store.go`. | Foundation transaction unit test; PostgreSQL outbox rollback/commit test. |
| E02 | Identity producer execution consistency | Already compliant | Identity retains Core envelopes and source-specific operation behavior; audit transformation uses the existing producer helper. No generic event framework was added. | Full backend tests plus focused Identity producer tests. |
| E03 | Account correlation/causation transport metadata | Fixed | Account Changed copies nonempty IDs from its Core envelope into transport metadata. | Account producer test compares envelope and metadata IDs and checks absence outside context. |
| E04 | Account transactional publication | Fixed | Account Changed rejects calls without an active business transaction; mutation call sites run inside their UnitOfWork. | Account producer SQLMock transaction test; real PostgreSQL outbox rollback/commit test. |
| E05 | Integration Activity constants and helper ownership | Fixed | Action and asset values use Integration event constants; validation and required-store error have service-owned locations. | Integration Activity unit tests. |
| E06 | OAuth activity ownership binding | Fixed | Verified project callback narrows to the fetched Connection tenant after state/generation checks; ordinary tenant execution remains unchanged. Infrastructure ownership validation is unchanged. | OAuth strategy test asserts tenant target, preserved workload identity/capability and active transaction; PostgreSQL test verifies the actual Infrastructure EventStore persists the trusted tenant, project and Integration source metadata and rejects project-scope tenant claims. |
| E07 | Audit identity package placement | Fixed | UUIDv5-compatible SHA-1 identity helper moved into `events/consumers/activity/operations/process/helpers`; `events/identity` removed. | Audit deterministic projection and replay tests pass. |
| E08 | Audit mapper ownership | Fixed | Activity mapper now converts Core Audit envelopes to Activity entities; process helper retains identity/hash logic. Bootstrap and replay inject the same mapper contract. | Mapper field/normalization test; Audit consumer, replay and PostgreSQL integration tests. |
| E09 | Resource implementation enforcement | Fixed | Checker requires exactly `<resource>/impl/<resource>.go`, including missing, empty, nested, wrong-name and extra source rejection. | Architecture checker filesystem fixtures and Platform architecture command pass. |
| E10 | Operation implementation enforcement | Fixed | Every discovered operation requires matching root contract and exactly `impl/<operation>.go`; AST rejects implementation logic in contract roots. | Architecture checker self-tests and Platform architecture command pass. |
| E11 | Event directory and DTO ownership | Fixed | Shared helpers/constants are exempted correctly; unapproved event-root packages and nested `events/dto` wire schemas are rejected. | AST/path self-tests and Platform architecture command pass. |
| E12 | Broker and concrete dependency enforcement | Fixed | Business event packages reject direct NATS/Watermill, concrete mapper/validator/repository/provider imports; Infrastructure broker imports remain allowed. | Import-aware checker self-tests, including aliased imports, and Platform architecture command pass. |
| E13 | Real NATS JetStream verification | Fixed | Adapter provisions and binds persistent durable consumers rather than allowing Watermill unsubscribe to delete them. | Real isolated authenticated NATS 2.11.9 JetStream integration suite passes publish/consume, Nack redelivery, metadata, scoped deduplication, durable restart and cancellation. |

## Final verification

Passed on this worktree:

- Annotation generation through `make backend-build` and `make backend-test`.
- `make backend-build`, `make backend-test`, and `make backend-lint` (formatting, Platform architecture, Identity architecture and entity/repository ownership).
- `make school-backend-build`, `make school-backend-test`, `make internal-backend-build`, `make internal-backend-test`, and `make platform-lib-test`.
- All five Platform, School, Internal Tool, Core and Platform library dependency checks.
- `go vet` on modified Audit, Foundation, Identity, Integration and Infrastructure packages with the generated source overlay.
- Focused Foundation/Identity producer, Integration Activity/OAuth, Audit consumer/mapper/replay, Infrastructure NATS and outbox tests.
- PostgreSQL 16 integration tests for Identity RBAC, Integration mail delivery, Audit activity/project activity/split storage and Infrastructure outbox ownership/atomicity.
- NATS JetStream integration tests against isolated authenticated NATS server version 2.11.9.
- `bash scripts/backend/check-platform-architecture.sh` and `git diff --check`.

Disposable PostgreSQL and NATS containers were started only for these checks and stopped afterward. Database-only integration tests are not implied by package compilation; the listed database suites were executed with explicit disposable DSNs.
