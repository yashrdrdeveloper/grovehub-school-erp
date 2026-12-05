# Identity refactoring roadmap — Audit and Foundation alignment

**Branch:** `refactor-identity`  
**Baseline:** merged `develop` at `3756fee76859c72eca2dee676a870f4a3e5cf386`  
**Status:** Batch 1 implementation: obsolete delegation references replaced using the live Effective authority contract; destructive baseline migration removed and nonempty legacy audit-journal retirement blocked. Independent Identity CI added. Remaining architecture work and actual build/test results are tracked separately.

Read [identity-refactor-inventory.md](identity-refactor-inventory.md) alongside this roadmap. The inventory enumerates all 464 tracked Identity files from the exact baseline, with work package, action and review gate. Selected high-risk implementations, contracts, migration SQL, CI logs, and the actual reference architectures were inspected. The remaining files are assigned explicit review work; path-based inventory is not a claim of a completed line-by-line implementation audit.

## 1. Reference architecture and scope

References at the same baseline:
- [Audit architecture](../../../../audit/internal/resources/docs/engineering/architecture.md): trusted source-bound producer policies, generic redacted projections, deterministic occurrence identity, checked mapper/validator annotations, scoped read/write chains, typed startup and joined workers, authorization before business processing.
- [Foundation architecture](../../../../foundation/internal/resources/docs/engineering/architecture.md) and [Foundation plan](../../../../foundation/internal/resources/docs/engineering/foundation-refactor-plan.md): typed Bootstrap, migration safety, read-only schema checks, restricted routes, generated clients/mappers/search where supported, operation-specific repositories, canonical validation boundary, shared predicates, explicit event-store transaction enforcement, internal Audit policy and independent CI.
- Core public capabilities and the repository engineering standards remain authoritative. Neither reference is a license to copy its assumptions blindly: Foundation stores global persons; Identity is project/tenant security-sensitive; Audit stores scoped projections. Identity must authorize direct service and in-process calls, not rely only on a gateway or a DTO validator.

| Area | Identity | Audit | Foundation |
|---|---:|---:|---:|
| Tracked files | 464 | 308 | 200 |
| Public client files | 11 | 5 | 2 |
| Repository files | 99 | 48 | 25 |
| Service files | 126 | 63 | 47 |
| Controller files | 22 | 15 | 11 |
| Test/support files | 65 | 26 | 38 |

### Ownership and non-goals

Identity owns accounts, credentials, authentication, session lifecycle, proofs and invitation intent, roles, permission/feature catalog, account-role assignments, approval workflows and Identity's resource projections. Foundation owns Person and normalized contacts. Registry owns authoritative project/tenant/workload identity and tenant state. Integration owns external email provider connections and delivery; Infrastructure owns durable asynchronous messaging; Audit owns ingestion, storage and replay. School-specific workflows and policies stay in the school project. Platform interfaces may use project and tenant scope but must never hardcode school semantics.

No feature expansion, UI redesign, OAuth sign-in rollout, new permission model, new storage engine, or production deployment in this refactor. Preserve externally used HTTP routes, response shapes, error definitions, cookie contracts, approved authority rules, and database invariants unless an explicitly documented breaking change is migrated atomically. The service has not been deployed according to project direction: redundant compatibility layers may be removed, but never silently discard non-disposable data or weaken security. Preserve public sign-in/recovery routes; do not mechanically make authenticated end-user Identity routes restricted.

## 2. Verified baseline findings and priorities

| Priority | Evidence | Required resolution |
|---|---|---|
| P0 | Platform CI at baseline fails in account transition, account update and registration resend on undefined permission.SchoolDelegable. | Correct delegation semantics in all three files. Resolve registered built-in and project-owned permissions against authoritative tenant/project state and effective actor rights. A namespace parser or a rename alone is not authorization. Preserve fail-closed behavior. |
| P0 | 000001_create_identity_schema.sql Up drops identity CASCADE and identity_schema_migrations; Down drops identity. | Establish non-destructive startup/migration path. Review every SQL Up/Down, history and current schema before deciding consolidation on explicitly disposable DBs. No runtime DDL, destructive reset hidden in migrations or history erasure. |
| P0/P1 | client/auditpolicy exposes ValidateActivity and ProjectEvent plus event schemas and constants; build.go constructs Audit from that public package. | Internalize Identity-owned validation/redaction and move consumers atomically. Preserve subject assignment, allowlists and projection semantics; no raw secrets/PII in Audit outbox. |
| P1 | client/account/account.go declares restricted GET and POST search; bootstrap/impl/client.go registers controllerGraph HTTP routes, including protected/public groups. | Verify generated paths, actual mux and external consumers. Use explicit dedicated internal mux and equivalent scope/authority checks. Preserve protected browser paths and do not add legacy dual routes. |
| P1 | bootstrap Dependencies.TenantState is a slice; New uses variadic lookup, silently ignores counts other than one. Build checks raw nil; audit producer created before validated dependencies; Build instantiates project catalog repository/controller directly. | Replace with singular typed lookup after caller migration, validate all required dependencies and configuration, read-only schema readiness; separate composition and runtime lifecycle. |
| P1 | bootstrap services graph constructs multiple mappers, directly creates repositories, uses concrete policy/catalog pointers and wraps account/authentication implementations. | Single composition root, resource-owned typed dependencies, remove proven redundant wrappers only after tracing security behavior. |
| P1 | Account protected controller and public auth controller each combine numerous operations; project catalog restricted lifecycle uses handwritten handler factory and manual paths. | Split per endpoint; shared typed runner with explicit authorization, limits, deadline, error mapping and cookie behavior. Use generated routes only where supported. |
| P1 | Account/role/approval search config uses symbolic DTO keys; Role.Search explicitly scopes tenant in SQL. | Use allowlisted shared field registry; verify annotation generator literal requirements. Never replace scoped search with unscoped generated query. |
| P1 | Account event producer manually builds snapshots/messages; resource Audit recorder explicitly checks transaction; public Audit policy owns typed redaction. | Align producer contracts and transaction/source enforcement; retain domain versus audit event separation and delivery identity. |
| P1 | Guarded account wrapper enforces route policy; approval authority and execution are separate; role delegation Preview checks effective old/new sets. | Keep security boundary and lock/recheck semantics. Review all approval/cutover/state paths before removing decorators. |
| P1 | Authentication RecoveryGuard and invitation Worker own many security-sensitive actions; normal login and refresh are separate implementations. | Split coherent operations, preserve proof consumption, generation, revocation, non-enumeration, claim fencing and safe mail delivery. |
| P2 | Invitation client uses @Proxy and public aliases/adapters; authentication exposes Client and Verifier alias. | Classify actual consumers; use @RequestLine for true HTTP contracts, retain typed local worker/verification interfaces where genuinely needed, remove unused aliases. |
| P2 | Identity architecture docs are stale (migration warning, older admin model and literal escaped linebreaks); formatting inconsistent. | Update living docs and OpenAPI after behavior is verified; require formatter and independent compile gates. |

Baseline CI evidence: [Foundation pass](https://github.com/yashrdrdeveloper/grovehub-school-erp/actions/runs/46727085243), [platform failure](https://github.com/yashrdrdeveloper/grovehub-school-erp/actions/runs/46727085099), [same failure on original develop](https://github.com/yashrdrdeveloper/grovehub-school-erp/actions/runs/46711897329). Foundation compile is independent, not evidence that Identity or the full platform compiles. Record actual CI status at each batch.

## 3. Refactoring standards

- Root exposes only main.go and deliberate client contracts. Keep resource implementations internal/app, all docs and tests inside internal/resources; no public business validators, SQL, private DTO rules or policy implementation.
- Resource package owns interface; implementation in impl; complex operations in operations/<usecase>/{flows,strategies,helpers,constants,impl}; simple operations may remain direct. No artificial strategy for one assignment; no empty scaffolding.
- Reuse Core utils.IsEmpty/IsNotEmpty, IsNull/IsNotNull, IsEqual/IsNotEqual, UUID/normalization, pipeline, errors, database and search capabilities. Keep normal Go error handling, numerical comparisons, SQL and generator-required literals. No domain logic in Core.
- Use supported @Entity, @Repository, @Routes, @Client, @RequestLine, @Service, @Validator, @Mapper/@Mapping, @ChainOfResponsibility, @Strategy, @Transactional, @PatchRequestDto, @Searchable, @RouteLimit and DTO annotations where semantics fit. Inspect generator first; one supported annotated mapper interface may constrain resource organization. Use explicit mapping for unsupported aggregates, slices and security projections. An annotation is not a transaction or authorization mechanism.
- Normalize once at the canonical boundary; DTO tags and resource rules agree; preserve PATCH omitted/null/value, error precedence and password byte semantics (never trim or casefold passwords). Validate direct service calls where required. Bind trusted project/tenant/principal before sensitive lookup or business validation.
- Explicit typed dependency injection; no optional variadic security dependencies, service locators, arbitrary context keys, nil fallbacks, ad hoc background contexts or unchecked type assertions. Preserve expected errors and fail closed.
- Centralize capability codes, route policies, error codes, enum values, search field names, config keys, SQL fragments, metadata and limits by owner. Do not centralize unrelated literals or invent shared abstractions.
- Read-only and write repositories must scope every relevant row; locks and authorization snapshots must be consistent under concurrency. Preserve parameterized SQL, version checks, constraints, transactional outbox. Do not use an in-memory mock as proof of transaction semantics.
- Format touched files in each batch, regenerate overlay, compile independently, review diff and actual callers. No generated files committed. Tests and coverage expansion follow architecture, but update existing fixtures/imports immediately when contracts change.

## 4. Target layout (logical, not placeholder directories)

```text
services/identity/
├── main.go
├── client/
│   ├── account/{account.go,constants/}
│   ├── authentication/authentication.go
│   ├── invitation/
│   └── projectcatalog/                  # typed contracts only
└── internal/
    ├── app/
    │   ├── bootstrap/{bootstrap.go,dependencies.go,contracts/,constants/,helpers/,impl/}
    │   ├── config/{config.go,constants/,helpers/,impl/}
    │   ├── constants/{capability/,error/,events/,permission/,feature/,persona/,role/,searchfield/}
    │   ├── controller/{constants/,helpers/,<resource>/<tier>/{interface,impl/}}
    │   ├── client/<resource>/impl/
    │   ├── dto/<resource>/
    │   ├── entity/
    │   ├── events/{auditpolicy/,producers/<resource>/}
    │   ├── mappers/<resource>/{interface,helpers/,impl/}
    │   ├── repository/<resource>/{interface,constants/,helpers/,impl/}
    │   ├── services/<resource>/{interface,helpers/,constants/,impl/,operations/}
    │   ├── validators/<resource>/{interface,constants/,helpers/,impl/}
    │   ├── routes/
    │   ├── strategies/command/
    │   └── transport/cookies/
    └── resources/{api/,docs/,migrations/,templates/,tests/}
```

Resource-first ownership takes precedence over literal folder symmetry. Use one interface file per meaningful contract; narrow readers/writers/guards by actual call sites. No school-specific names in generic policies. No duplicate compatibility versions of normalized operations once callers are migrated.

## 5. Phases and implementation batches

### P0 — Baseline, compile repair and safety (first batch)

Create Identity architecture workflow modeled on Foundation: formatting, annotation generation, `go build -overlay=.generated/overlay.json ./services/identity/...` from backend/projects/platform. Include dependency and relevant script changes in triggers; allow manual dispatch. Record full-platform CI separately.

Inspect actual use of permission.SchoolDelegable in:
- services/account/operations/transition/normalized.go
- services/account/operations/update/impl/normalized.go
- services/registration/operations/resend/impl/normalized.go

Compare constants/permission/{delegation,project,set,catalog}.go, authorization/operations/{evaluate,delegation}, repository/authorization/snapshot.go and approval authority checks. Determine if effective permissions already enforce project ownership and feature entitlement; use that proof rather than merely accepting a syntactically valid project code. Deny unknown/platform-only, foreign-project, inactive, disabled or unheld grants. Preserve old/new permission set and authority locks. Remove obsolete school naming, not its protections. Gate: independent Identity and platform executable compile or precise remaining unrelated errors.

Inspect all migration files (27 SQL and migrate.go). Prevent destructive initial Up/Down and invalid history reconciliation. Prefer safe forward migration history if any non-disposable DB exists. A new baseline/reset is permitted only for documented disposable environments; prove full schema parity across credentials, accounts, sessions, proofs, invitations, RBAC, approvals, receipts and project ownership. Gate: review SQL dependencies and state tracking; later apply to disposable PostgreSQL.

### P1 — Bootstrap, dependencies, configuration and runtime

Align 18 bootstrap files, config and main.go to Audit/Foundation. Validate typed database, Foundation client, Integration client, EventStore and authoritative tenant-state lookup before constructing Audit or workers. Replace TenantState slice and variadic options with explicit contracts; update launcher and test fixtures in same batch. Add bounded read-only schema readiness via repositories (not migrations), structured errors and config validation. Separate graph into repository/service/controller/client/events/worker files. Construct mapper and validator once per resource. Separate projectcatalog lifecycle/provision composition from runtime builder. Require explicit worker dependencies and cancellation, join, idempotent close. Preserve root invitation delivery reader and reconciler only if actual consumers need them; move work behind typed capability. Gate: no nil fallback for security, schema errors before starting workers, generated route limits retained.

### P2 — Clients, routes and controller transport

Inventory all 22 controller files and 11 client files, route contracts and launcher/gateway call sites. Split account and auth controller methods into operation files; centralize common body limits, no-store, strict JSON/query parsing, error translation and bounded context. Use interface-returning constructors with typed dependencies. Keep `@RouteLimit` generated methods/rates and exactly one owner for route registration. Public auth/activation remains public; authenticated self/admin/RBAC routes remain protected; project catalog/session resolution use explicitly authorized restricted workload routes. Validate external workload scope before decoding; reject wrong method/path/query and cross-project grants. Preserve distinct internal versus external mux; reconcile client/account restricted RequestLines with actual routes, never bypass Guarded/policy checks. Migrate actual local invitation reader consumers; no false HTTP annotation for a direct reader. Verify frontend/OpenAPI bindings and all caller paths. Gate: route/verb/tier matrix, rate limits and client generation pass.

### P3 — DTOs, entities, constants, mappers and validators

Review 25 DTOs, seven entities, 11 existing constant files, nine validators and three mappers. Move statuses/purposes/events and field constants to domain owners; preserve JSON, GORM tags, UUID types, PATCH tri-state, password token purpose and timestamps. Review role and approval DTO payloads for tenant/project authority identifiers; do not expose credentials, token hashes, encrypted mail or session secrets. Expand supported annotations matching tags and existing semantics. Extend the existing annotated mapper safely, with explicit aggregate/embedded/slice mapping if generator cannot handle it; make role/approval mapper interfaces consistent without duplicate generated mapper ownership. Replace DTO-exported search keys where feasible, retain generator literals. Establish canonical typed validation for account, role, account-role, approval, catalog and auth; explicit authorization precedes business validation where direct calls are supported. Validate normalized inputs once, avoid duplicate parsing, preserve security-specific password/secret handling. Gate: generator and contracts pass; invalid input never reaches mutation repositories.

### P4 — Repositories and search

Refactor 99 files by resource; do not redesign schema merely for style. Narrow contracts for accounts read/setup/status/metadata/registration, authority/authorization/ownership, role catalog/lifecycle/permissions, approval/read/policy, accountrole replacement, credential/token/session/invitation and projectcatalog/RBAC/registry. Split oversized implementations by operation; centralize parameterized query and constraint constants and deterministic PostgreSQL error translation. Maintain trusted project/tenant predicates in every read/write, joins, cursor and lookahead; preserve optimistic versions, authority/last-admin checks, lock ordering, generation and transaction boundaries. Review invitation claim/cooldown/suppression and token atomic use/attempt count. Keep repository SQL out of services. Use @Searchable for account/role/approval only if generator supports scoped base queries and matching projection; otherwise retain explicit safe coresearch query and documented exception. Validate cursor compatibility and projection hydration. Gate: no broadened scope, no raw user SQL, independent compile.

### P5 — Authorization, RBAC, approval and registry lifecycle

Do this before rewriting account mutation/auth flows. Establish shared typed execution/authority policy using platform session/scope and authoritative tenant state. Remove schoolgateway aliases for generic platform concepts. Refactor authorization evaluate/protect/delegation, security principal/execution/routepolicy and capability discovery; fail closed for missing scope/unknown route/foreign project/inactive feature or tenant. Route policy centralizes codes instead of repeating method strings throughout wrappers. Keep route-level admission separate from object-level permission. Effective permission checks must include project ownership, entitlement and active roles. Preserve separation of permissions, role grants, account assignments and approval authority.

Approval service: split create/read/cancel/decision/executor/effect/target operations and state helpers. Retain request integrity, immutable target snapshot/fingerprint, requester/reviewer separation or explicit authorized self-approval policy, role/permission authority, expiration, version checks and idempotent execution. Re-evaluate live authority inside the same locked transaction before effect. Audit success and failure according to existing contracts, never turn preview into execution permission. Role/accountrole create, draft, replace, lifecycle and permission preview must preserve last-admin and effective-set rules. Project catalog/registry/RBAC provision must validate project ownership, receipt/idempotency and cutover readiness; no school-specific business logic. Gate: protected and restricted authorization matrix and no privilege escalation by architecture changes.

### P6 — Account and registration/invitation operations

Account service owns Create/Get/Update/Search/Transition/Resend/Setup and PersonProfile. Align resource-first interface/impl/operations, remove redundant Normalized/Guarded/Onboarding layers only after mapping their exact protections into canonical operations. Preserve typed lifecycle and metadata versions, no-op/retry behavior, suspension/deactivation session revocation, authority locks, setup eligibility and proof consumption. Foundation Person access must use public typed client with verified delegation; Identity never edits Foundation tables. Registration preserves idempotency and Foundation resolution before account/invitation intent persistence. No cross-service ACID promise: document reconciliation/repair for partial Foundation success. Ensure account search uses injected validator and scoped repository.

Invitation creation/resend: separate mail intent, token generation, template rendering, encryption, approved sender, cooldown, claim/send/complete/suppress/retry. Preserve after-commit delivery, lease fencing, encrypted secret storage, non-logging, uncertain provider result handling and reconciliation. Integration owns provider sending; never retry a possibly delivered message blindly. Gate: no duplicate event/invitation on idempotent replay; transaction and failure paths remain explicit.

### P7 — Authentication, credentials, session and proof flows

Refactor auth operations one at a time using existing behavior as specification: login, refresh, forgot, proof validate/exchange, setup/reset, change password, logout/logoutall, me, session list/revoke, reauthenticate and tenant reconciliation. Keep opaque token contracts, Argon2id, constant-time comparisons, rate limits, cookie-only web tokens, trusted Origin/CSRF, grant separation, token expiry/use/version/attempt limits and session generation. Preserve non-enumerating responses and transient-versus-invalid error classification; no logging passwords, token hashes, proof URLs or raw cookies. Refresh rotation must remain atomic; explicitly document current replay-family limitations instead of silently adding behavior. Reauthentication recent-time checks and session invalidation cannot be bypassed by direct calls. Refactor large RecoveryGuard into operation-specific authorization/proof helpers; preserve rejected-login/reauth Audit behavior. Remove unimplemented OIDC placeholder only if no real caller, no new OAuth feature. Keep cookie transport separate from service logic. Gate: public/protected route limits and cookie attributes unchanged; no sensitive response fields.

### P8 — Event producer and Audit alignment

Review 19 existing event files plus all public auditpolicy files and all producer callers. Move auditpolicy/{policy,events,snapshot,invitation,internal/dto/snapshot} into internal/app/events/auditpolicy and resource-owned DTOs as appropriate. Keep one private policy constructor interface to bootstrap; private validate/project callbacks, no public forwarding facade. Find launcher/test/other service imports; migrate atomically and add repository-wide import guard. Centralize source, asset, operation/event type, metadata constants; use Core predicates. Preserve Audit generic producer.Policy contract: ValidateActivity, SubjectAccount and ProjectEvent; trusted policy assigns self-search visibility. Validate source, operation, scope, actor/subject, aggregate/version and accepted redacted details. Never publish credentials, tokens, invitation secrets, full user snapshot or raw PII to Audit.

Use explicit interfaces and source-bound transactional EventStore adapters for domain and typed audit publication. Retain Identity domain topic contracts, Audit unified audit_activity, deterministic occurrence identities, correlation/causation, operation semantics, no-op suppression, tenant scope and replay deduplication. Account/metadata/role/approval/registration/invitation producers own typed snapshots and projection helpers; do not duplicate Audit transport logic. Authentication failure occurrences outside mutation transactions require an explicit appropriate transaction, not silent Audit omission. Document which events are domain-only versus audited and which errors roll back state. Infrastructure owns broker/worker delivery; never add a second outbox. Gate: projection ownership, source/provenance and transactional ordering reviewed; independent generation and build.

### P9 — Final architecture review, callers, documentation and CI

Review every inventory row, mark inspected/changed/retained with rationale and commit; remove dead constructors, aliases, unused constants, empty files, duplicated rules and unsupported annotations only after call-site scan. Format all Identity source and resource Go files; independent overlay compile, full platform build, generated client/OpenAPI checks and dependent school/internal-tool compile. Identify any shared Core/platform fixes separately and justify them; avoid unrelated changes. Update architecture, bootstrap-admin runbook, product workflows and OpenAPI. Keep tests in resources, fixtures aligned. No merge until approved verification status and known blockers are reported. This phase is architecture completion, not a coverage claim.

### P10 — Tests and 100% coverage (after architecture review)

Expand Ginkgo/Gomega with @Mock/@Testing and supported suite lifecycle annotations. Mirror every source file under internal/resources/tests; pure helpers/table cases, service short-circuit and failures, auth/tenant/role/approval decision matrix, mapper redaction, generated route/client contracts, bootstrap failure, worker cancellation and lease fencing. PostgreSQL integration on disposable databases for migrations, unique keys, lock ordering, role/approval concurrency, idempotency, session/proof rotation and revoke, transaction rollback with outbox, replay and cross-tenant denial. Integration provider sandbox for delivery failures/uncertainty; no real unsolicited sends. Measure Identity and touched Core coverage honestly (100% target, report actual uncovered statements and any generated exclusions). Run race/concurrency tests where supported; no weakened assertions to achieve coverage.

## 6. Batch execution order and verification

| Batch | Work | Stop/go gate |
|---|---|---|
| 1 | P0 compile repair, migration safety, independent CI | Correct authorization semantics; report compile and SQL review |
| 2 | P1 bootstrap and config | Valid typed composition, safe startup and shutdown |
| 3 | P2 controllers/clients/routes | External and internal contract parity |
| 4 | P3 DTOs/constants/mappers/validators | Generator and DTO semantics preserved |
| 5–6 | P4 repositories, scoped search, locks | Resource ownership and scoped SQL |
| 7–8 | P5 authorization/RBAC/approval/catalog | Fail-closed authority; no bypass |
| 9–10 | P6 account/registration/invitations | Idempotency, lifecycle, mail and Foundation boundaries |
| 11–12 | P7 authentication/security/session/credentials | Auth flow and cookie/proof invariants |
| 13 | P8 Audit and event publication | Source-bound safe projections, transaction |
| 14 | P9 final compatibility and docs | Independent + platform builds, inventory closure |
| 15+ | P10 tests/coverage after approval | Measured tests and coverage, no hidden failures |

Batch numbers are planning estimates, not commitments; split when security or review requires. For every batch: verify branch head, inspect actual source and consumers, commit atomically with a focused message, verify remote ref, review CI and record known failures before proceeding. Do not change develop during implementation. Update the inventory dispositions and actual verification results as work progresses.

## 7. Cross-service contracts to trace

- Launcher bootstrap dependencies, service graph, public/restricted gateway, access verifier, route policy, rate limit and tenant-state lookup.
- Registry project/tenant/workload ownership, generation, catalog/activation/entitlement provisioning, project capability namespace and receipts.
- Foundation client/person DTO and Person resolution, external workload authorization, global-versus-tenant scope and idempotency.
- Audit producer policy, event projection, subject account, replay/receipt consumers; no audit import of Identity internals.
- Integration connection and mail reconciliation contracts, invitation worker delivery statuses.
- Infrastructure EventStore, BindEventSource, core database context-bound transaction, outbox retention/claim.
- School/internal-tool project clients, frontend generated OpenAPI callers, deployment/CLI bootstrap, migration history and secrets/config.
- Shared Core annotation, error/search/pipeline/utils libraries and platform session/scope contracts.

Check all actual callers before removing or renaming interfaces. Path inventory is complete for Identity; external call-site enumeration is an implementation gate, not yet exhaustive.

## 8. Definition of done

- No unresolved Identity compile error or unauthorized fallback; all required dependency and schema checks fail closed.
- No destructive deployment migration; intentional disposable reset documented separately.
- Public client contracts contain no private policy implementation; no school-specific platform behavior; protected and restricted boundaries explicit.
- Resource-first operations, narrow repos, supported annotations, Core predicates and canonical validation; scoped search and locks retained.
- Credentials/proofs/session/cookie/approval/invitation security invariants and transactional event/Audit guarantees retained.
- Independent Identity formatting, annotation generation and build, full platform and consumer builds verified; OpenAPI/docs accurate.
- All 464 baseline file dispositions closed or replaced with traceable new paths; architecture and test coverage reported separately.
- Test expansion and measured 100% coverage target completed only in P10; no fabricated pass/coverage result.

## Verification checkpoint after Batch 2

Independent production Identity compilation and annotation generation passed on 8f84132c (CI 46733869778). Platform executable compilation passed (CI 46733869750); the relocated operator test/coverage gate failed. Legacy rbacmigration test imports remain a P10 blocker. Batch 3 separates configuration parsing and validation, moves startup schema checks into repository ownership, and adds all four receipt tables to readiness. Existing test coverage is not established.

## Repository composition checkpoint

Role draft-permission and lifecycle writers and account-role replacement now receive the authority locker and read dependencies explicitly. Bootstrap shares the existing typed instances, and existing integration fixture constructor calls are aligned. The SQL, lock ordering and transaction callbacks are unchanged. Project-catalog and RBAC provisioning repository composition remain to be reviewed. The relocated operator coverage gate and legacy migration references in integration fixtures remain separate verification work; no coverage expansion is part of this batch.

Project-catalog entitlement and first-grant provisioning now receive the shared authority locker, and provisioning receives the same authorization snapshot reader for both pre-grant and post-grant validation. Initial RBAC provisioning receives an explicit administrator reader at the offline CLI composition boundary. Missing required dependencies are denied before the relevant mutation transaction. Global exclusive locking, tenant generation checks, receipts, scoped SQL and transaction ordering remain unchanged. This is a constructor/composition change; remaining repository annotation review and complete verification are separate gates.

Approval-policy readiness now receives its authority locker, RBAC readiness reader and administrator reader from bootstrap. Its existing integration fixture calls have been adjusted; legacy migration fixtures still need semantic migration before integration verification. The three injected role/assignment writers reject absent required dependencies before opening the authority transaction. Compile-time interface assertions were added for five narrow repository implementations, and the active-role catalog SQL is now resource-owned. The existing seven entity-backed @Repository declarations were reviewed against the annotation catalog; this annotation is ownership metadata, not dependency injection or CRUD generation. Multi-entity projections and lock/receipt operations remain explicit rather than claiming a misleading entity annotation. Scoped SQL and locking behavior are retained.

Global authority guard construction now requires an explicit administrator reader; its exclusive-lock and last-administrator checks are preserved. Account metadata, registration, status and search use equivalent Core predicates, and account projection/search SQL fragments are owned by repository constants. Import ordering in the five adjusted integration fixtures was corrected using the preceding CI formatting diff. Remaining integration migration compatibility is not claimed as complete.

Account service composition now uses an explicit update operation instead of optional variadic arguments and a typed execution gate. The guarded facade uses a private service dependency, with public setup operations explicitly delegated to the proof boundary. Protected account route policy keys are shared between admission and the policy inventory. The original authorization sequence, approval-only lifecycle denial, setup proof checks and attempt reservation ordering remain intentional. Existing constructor fixtures were aligned; coverage and integration execution remain separate.

Account read composition now receives Get and Search operations directly from bootstrap and exposes the read contract from the account package. Registration implementation moved beneath register/impl, with no forwarding compatibility package. The existing registration constructor fixture was migrated. Invitation worker tenant lookup is explicit; sender dependencies are private and required dependencies are checked. The existing idempotency, proof, tenant authority, delivery lease and transaction behavior is retained. Integration fixture execution and exhaustive caller verification remain outstanding.

Setup proof admission is now an interface shared by Account and Authentication; missing typed dependencies fail closed. Setup and update operations declare their compile-time contracts and use Core dependency predicates. Setup refuses missing role/snapshot dependencies before reserving an attempt. Authentication proof inspection moved to a dedicated operation with a read-only account dependency. Invitation and recovery guards remain separate admission boundaries; attempt reservation, tenant locks, generation validation and proof inspection semantics are preserved for configured dependencies. Constructor composition and wrapper encapsulation remain subsequent tasks.

Authentication service now consumes a typed Operations bundle; bootstrap owns production construction of all thirteen operations including the normal login strategy. The normal strategy receives its login operation explicitly. The two integration fixture compositions were migrated without retaining a legacy constructor. Onboarding and recovery guards now embed a private delegate rather than exposing the underlying authentication.Service field, preserving existing method dispatch and admission/transaction behavior. Authentication audit extraction and full integration execution remain separate tasks.

Login and Refresh now have separate operation interfaces and impl packages. Their production bootstrap and existing integration fixture constructors target the new implementation packages. Shared authentication constants own session and grant lifetimes, secret sizes, proof-purpose identifiers, reset attempt limit and recent-authentication window; cookie lifetimes use the same values. Login and Refresh reject absent dependencies with the existing public errors. No protocol values, session rotation semantics or token formats were changed. Other proof consumers and audit producer extraction remain follow-up work.

## Structural closure checkpoint

Four final closure batches replace further discretionary structural iteration. See [inventory](identity-refactor-inventory.md) and [path reconciliation](identity-refactor-path-reconciliation.md) for exact snapshot dispositions and remaining verification limits. P10 remains separate; no coverage claim. Final CI is required before declaring the architecture gates green.

## P10 execution checkpoint — baseline first

Identity architecture passed on `131ce94f96f1f327825770698da30c8830d8b380` (run 47528734104); platform operator coverage passed at 259/259 statements (run 47528734155). This is not Identity-wide coverage. Structural scope remains closed. The separate testing workflow compiles maintained test fixtures without running database integration suites, runs existing unit tests with production-package coverage, and retains logs and profiles even on failure. Partial profiles are diagnostic only. P10 order: repair existing tests, establish measured unit coverage and close gaps, exercise disposable database and security/contract scenarios, and enforce the measured 100% target with explicit scope and evidence. Do not weaken assertions or introduce artificial exclusions.
