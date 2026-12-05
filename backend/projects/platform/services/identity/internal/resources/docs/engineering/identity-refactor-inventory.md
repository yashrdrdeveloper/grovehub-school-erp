# Identity file-level refactor inventory

Baseline: `3756fee76859c72eca2dee676a870f4a3e5cf386` — 464 tracked files; exact recursive Git tree, not generated overlay. Paths are relative to `backend/projects/platform/services/identity/`. This is a complete path inventory and implementation checklist, not a claim every file's contents were individually reviewed. Targeted high-risk files have specific findings in the roadmap; other dispositions are proposed from ownership/path and require source/caller review before edits. P0–P10 refer to [identity-refactor-plan.md](identity-refactor-plan.md). All rows start pending; update status and commit after implementation. No production files or tests changed in the planning commit.

## Summary

| Group | Files |
|---|---:|
| client | 11 |
| internal/app/bootstrap | 18 |
| internal/app/client | 2 |
| internal/app/config | 2 |
| internal/app/constants | 11 |
| internal/app/controller | 22 |
| internal/app/dto | 25 |
| internal/app/entity | 7 |
| internal/app/events | 19 |
| internal/app/mappers | 3 |
| internal/app/repository | 99 |
| internal/app/routes | 1 |
| internal/app/services | 126 |
| internal/app/strategies | 3 |
| internal/app/transport | 3 |
| internal/app/validators | 9 |
| internal/resources/api | 1 |
| internal/resources/docs | 6 |
| internal/resources/migrations | 28 |
| internal/resources/resources.go | 1 |
| internal/resources/templates | 1 |
| internal/resources/tests | 65 |
| main.go | 1 |
| Total | 464 |

## client (11)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `client/account/account.go` | P2 | REFACTOR | Reconcile restricted RequestLine paths with registered mux; migrate actual callers, preserve scoped GET/search. |
| `client/account/constants/error.go` | P2 | REVIEW | Trace actual consumers and generated contract; expose DTO/error contracts only; remove unused aliases. |
| `client/auditpolicy/events.go` | P8 | MOVE / HIDE | Internalize event dispatch and invitation allowlist; centralize typed event constants and reject unknown types. |
| `client/auditpolicy/internal/dto/snapshot.go` | P8 | MOVE | Move private snapshot DTO to owning internal event policy/contract; no public internal-in-client tree. |
| `client/auditpolicy/invitation.go` | P8 | MOVE / HIDE | Internalize delivery projection; preserve attempt bounds, purpose/reason/status and no secret payload. |
| `client/auditpolicy/policy.go` | P8 | MOVE / HIDE | Move policy constructor internal; make ValidateActivity/SubjectAccount/ProjectEvent callbacks private; preserve failed-login actor rules. |
| `client/auditpolicy/snapshot.go` | P8 | MOVE / HIDE | Internalize redacted typed snapshot projection; verify scope, operation, actor, subject and permitted fields. |
| `client/authentication/authentication.go` | P2 | REVIEW | Keep necessary AccessVerifier contract; remove redundant Verifier alias only after caller migration. |
| `client/invitation/invitation.go` | P2 | REVIEW | Replace Proxy only if real HTTP contract; retain typed local delivery reader as needed. |
| `client/invitation/reconciliation.go` | P2 | REVIEW | Trace Integration mail.JobReader adapter; move wiring to owning composition if appropriate; no extra public policy. |
| `client/projectcatalog/projectcatalog.go` | P2 | SPLIT / REVIEW | Separate public catalog, lifecycle and provision DTO/contracts by actual ownership; preserve scoped capability and errors. |

## internal/app/bootstrap (18)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/bootstrap/bootstrap.go` | P1 | REVIEW / REFACTOR | Separate bootstrap.go responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/constants/bootstrap.go` | P1 | REVIEW / REFACTOR | Separate constants responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/constants/workers.go` | P1 | REVIEW / REFACTOR | Separate constants responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/dependencies.go` | P1 | REFACTOR | Replace TenantState slice with singular explicit lookup; update launcher/test composition atomically. |
| `internal/app/bootstrap/helpers/config.go` | P1 | REVIEW / REFACTOR | Separate helpers responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/impl/approval.go` | P1 | REVIEW / REFACTOR | Separate impl responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/impl/build.go` | P1 | REFACTOR | Validate all dependencies before Audit construction; read-only schema readiness; typed catalog composition; remove variadic lookups. |
| `internal/app/bootstrap/impl/client.go` | P2 | REFACTOR | Use dedicated scoped internal mux matching generated account client routes; do not mount whole public graph. |
| `internal/app/bootstrap/impl/entrypoint.go` | P1 | REVIEW / REFACTOR | Separate impl responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/impl/events.go` | P8 | REFACTOR | Internal policy and source-bound transaction store composition; distinguish Audit/domain publication. |
| `internal/app/bootstrap/impl/invitation.go` | P1 | REVIEW / REFACTOR | Separate impl responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/impl/operator.go` | P1 | REVIEW / REFACTOR | Separate impl responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/impl/reconciliation.go` | P1 | REVIEW / REFACTOR | Separate impl responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/impl/repository.go` | P1 | REVIEW / REFACTOR | Separate impl responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/impl/routes.go` | P1 | REVIEW / REFACTOR | Separate impl responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/impl/runtime.go` | P1 | REVIEW / REFACTOR | Separate impl responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/bootstrap/impl/services.go` | P1 | REFACTOR | Construct repositories in repository graph, share mapper/validator, inject typed contracts, preserve guard/worker dependencies. |
| `internal/app/bootstrap/impl/workers.go` | P1 | REFACTOR | Explicit worker dependencies, bounded contexts, joined/idempotent cancellation; preserve poll timing and warning. |

## internal/app/client (2)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/client/account/impl/account.go` | P2 | REVIEW / REFACTOR | Align account route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/client/invitation/impl/invitation.go` | P2 | REVIEW / REFACTOR | Align invitation route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |

## internal/app/config (2)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/config/config.go` | P1 | REVIEW / REFACTOR | Separate config.go responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/config/impl/config.go` | P1 | REVIEW / REFACTOR | Separate impl responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |

## internal/app/constants (11)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/constants/approval/catalog.go` | P5 | REVIEW | Retain canonical approval definitions; centralize actual duplicated constants; verify permission/feature/project semantics. |
| `internal/app/constants/error/identity.go` | P3 | REVIEW | Retain canonical error definitions; centralize actual duplicated constants; verify permission/feature/project semantics. |
| `internal/app/constants/feature/catalog.go` | P5 | REVIEW | Retain canonical feature definitions; centralize actual duplicated constants; verify permission/feature/project semantics. |
| `internal/app/constants/permission/administrator.go` | P5 | REVIEW | Retain canonical permission definitions; centralize actual duplicated constants; verify permission/feature/project semantics. |
| `internal/app/constants/permission/catalog.go` | P5 | REVIEW | Retain canonical permission definitions; centralize actual duplicated constants; verify permission/feature/project semantics. |
| `internal/app/constants/permission/delegation.go` | P0 | REVIEW | Existing TenantDelegable/IsDelegationCandidate distinction; ensure registered project authority, not string namespace alone. |
| `internal/app/constants/permission/project.go` | P0 | REVIEW | ProjectCodeOwner parses namespace only; never use as authorization proof. |
| `internal/app/constants/permission/registration.go` | P5 | REVIEW | Retain canonical permission definitions; centralize actual duplicated constants; verify permission/feature/project semantics. |
| `internal/app/constants/permission/set.go` | P5 | REVIEW | Retain canonical permission definitions; centralize actual duplicated constants; verify permission/feature/project semantics. |
| `internal/app/constants/persona/catalog.go` | P5 | REVIEW | Retain canonical persona definitions; centralize actual duplicated constants; verify permission/feature/project semantics. |
| `internal/app/constants/role/catalog.go` | P5 | REVIEW | Retain canonical role definitions; centralize actual duplicated constants; verify permission/feature/project semantics. |

## internal/app/controller (22)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/controller/account/protected/account.go` | P2 | REVIEW / REFACTOR | Align account route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/account/protected/impl/account.go` | P2 | SPLIT | Split create/get/search/roles/profile/update/transition/resend; keep policy and error contracts; remove variadic catalog. |
| `internal/app/controller/accountrole/protected/accountrole.go` | P2 | REVIEW / REFACTOR | Align accountrole route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/accountrole/protected/impl/accountrole.go` | P2 | REVIEW / REFACTOR | Align accountrole route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/activation/public/activation.go` | P2 | REVIEW / REFACTOR | Align activation route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/activation/public/impl/activation.go` | P2 | REVIEW / REFACTOR | Align activation route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/approval/protected/approval.go` | P2 | REVIEW / REFACTOR | Align approval route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/approval/protected/impl/approval.go` | P2 | REVIEW / REFACTOR | Align approval route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/approval/protected/impl/mutations.go` | P2 | REVIEW / REFACTOR | Align approval route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/authentication/protected/authentication.go` | P2 | REVIEW / REFACTOR | Align authentication route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/authentication/protected/impl/authentication.go` | P2 | REVIEW / REFACTOR | Align authentication route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/authentication/public/authentication.go` | P2 | REVIEW / REFACTOR | Align authentication route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/authentication/public/impl/authentication.go` | P2 | SPLIT | Split login/refresh/forgot/validate/exchange/reset; preserve rate limits, cookies, proof purpose, errors and non-enumeration. |
| `internal/app/controller/capability/protected/capability.go` | P2 | REVIEW / REFACTOR | Align capability route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/capability/protected/impl/capability.go` | P2 | REVIEW / REFACTOR | Align capability route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/helpers/errors.go` | P2 | REVIEW / REFACTOR | Align helpers route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/projectcatalog/restricted/impl/lifecycle.go` | P2 | REFACTOR | Preserve strict method/path, 64 KiB bound, workload/project authorization, errors; use supported generated route contract. |
| `internal/app/controller/projectcatalog/restricted/impl/projectcatalog.go` | P2 | REVIEW / REFACTOR | Align projectcatalog route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/role/protected/impl/role.go` | P2 | REVIEW / REFACTOR | Align role route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/role/protected/role.go` | P2 | REVIEW / REFACTOR | Align role route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/session/restricted/impl/session.go` | P2 | REVIEW / REFACTOR | Align session route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |
| `internal/app/controller/session/restricted/session.go` | P2 | REVIEW / REFACTOR | Align session route/client/controller boundary; verify authorization tier, generated paths, typed DTOs, strict input, error and limits. |

## internal/app/dto (25)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/dto/account/operations.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/account/params.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/account/request.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/account/response.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/account/roles.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/account/search_fields.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/accountrole/assignment.go` | P3 | REVIEW / REFACTOR | Preserve accountrole contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/accountrole/operations.go` | P3 | REVIEW / REFACTOR | Preserve accountrole contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/accountrole/response.go` | P3 | REVIEW / REFACTOR | Preserve accountrole contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/approval/authority.go` | P3 | REVIEW / REFACTOR | Preserve approval contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/approval/operations.go` | P3 | REVIEW / REFACTOR | Preserve approval contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/approval/read.go` | P3 | REVIEW / REFACTOR | Preserve approval contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/approval/request.go` | P3 | REVIEW / REFACTOR | Preserve approval contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/authentication/operations.go` | P3 | REVIEW / REFACTOR | Preserve authentication contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/authentication/request.go` | P3 | REVIEW / REFACTOR | Preserve authentication contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/authentication/response.go` | P3 | REVIEW / REFACTOR | Preserve authentication contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/capability/response.go` | P3 | REVIEW / REFACTOR | Preserve capability contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/invitation/delivery.go` | P3 | REVIEW / REFACTOR | Preserve invitation contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/registration/request.go` | P3 | REVIEW / REFACTOR | Preserve registration contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/registration/response.go` | P3 | REVIEW / REFACTOR | Preserve registration contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/role/operations.go` | P3 | REVIEW / REFACTOR | Preserve role contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/role/permissions.go` | P3 | REVIEW / REFACTOR | Preserve role contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/role/request.go` | P3 | REVIEW / REFACTOR | Preserve role contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/role/response.go` | P3 | REVIEW / REFACTOR | Preserve role contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/dto/role/search_fields.go` | P3 | REVIEW / REFACTOR | Preserve role contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |

## internal/app/entity (7)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/entity/account.go` | P3 | REVIEW / REFACTOR | Preserve account.go contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/entity/approval_request.go` | P3 | REVIEW / REFACTOR | Preserve approval_request.go contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/entity/credential.go` | P3 | REVIEW / REFACTOR | Preserve credential.go contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/entity/invitation.go` | P3 | REVIEW / REFACTOR | Preserve invitation.go contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/entity/password_token.go` | P3 | REVIEW / REFACTOR | Preserve password_token.go contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/entity/role.go` | P3 | REVIEW / REFACTOR | Preserve role.go contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/entity/session.go` | P3 | REVIEW / REFACTOR | Preserve session.go contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |

## internal/app/events (19)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/events/helpers/scope.go` | P8 | REVIEW / REFACTOR | Trace helpers scope.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/account/account.go` | P8 | REVIEW / REFACTOR | Trace producers account.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/account/impl/account.go` | P8 | SPLIT | Separate eligibility, safe snapshot, envelope and enqueue; bind verified scope/source and active transaction. |
| `internal/app/events/producers/account/operations/changed/changed.go` | P8 | REVIEW / REFACTOR | Trace producers changed.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/accountmetadata/accountmetadata.go` | P8 | REVIEW / REFACTOR | Trace producers accountmetadata.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/accountmetadata/impl/accountmetadata.go` | P8 | REVIEW / REFACTOR | Trace producers accountmetadata.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/accountmetadata/operations/changed/changed.go` | P8 | REVIEW / REFACTOR | Trace producers changed.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/approval/approval.go` | P8 | REVIEW / REFACTOR | Trace producers approval.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/approval/impl/approval.go` | P8 | REVIEW / REFACTOR | Trace producers approval.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/approval/operations/changed/changed.go` | P8 | REVIEW / REFACTOR | Trace producers changed.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/invitation/invitation.go` | P8 | REVIEW / REFACTOR | Trace producers invitation.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/registration/impl/registration.go` | P8 | REVIEW / REFACTOR | Trace producers registration.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/registration/registration.go` | P8 | REVIEW / REFACTOR | Trace producers registration.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/resource/impl/resource.go` | P8 | REFACTOR | Preserve active transaction, approval request identity and typed projection semantics; split event contracts. |
| `internal/app/events/producers/resource/operations/changed/changed.go` | P8 | REVIEW / REFACTOR | Trace producers changed.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/resource/resource.go` | P8 | REVIEW / REFACTOR | Trace producers resource.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/rolemetadata/impl/rolemetadata.go` | P8 | REVIEW / REFACTOR | Trace producers rolemetadata.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/rolemetadata/operations/changed/changed.go` | P8 | REVIEW / REFACTOR | Trace producers changed.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |
| `internal/app/events/producers/rolemetadata/rolemetadata.go` | P8 | REVIEW / REFACTOR | Trace producers rolemetadata.go producer contract; typed source/scope/version, redaction, transaction, no-op and idempotency; preserve event wire compatibility. |

## internal/app/mappers (3)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/mappers/account/account.go` | P3 | REVIEW | Retain supported @Mapper/@Mapping; verify explicit conversions and no credential/secret fields. |
| `internal/app/mappers/account/impl/account.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/mappers/role/role.go` | P3 | REFACTOR | Typed role mapper contract and implementation; generate only supported single-input projection. |

## internal/app/repository (99)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/repository/account/account.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; narrow interface to actual consumer contracts. |
| `internal/app/repository/account/constants/account.query.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/account/constants/metadata.query.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/account/constants/registration.query.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/account/constants/status.query.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/account/helpers/search/config.go` | P4 | REFACTOR | Preserve field allowlist and trusted expressions; use generator literals only if adopting supported scoped generation. |
| `internal/app/repository/account/impl/account.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/account/impl/metadata.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/account/impl/registration.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/account/impl/setup.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/account/impl/status.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/account/metadata.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; narrow interface to actual consumer contracts. |
| `internal/app/repository/account/registration.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; narrow interface to actual consumer contracts. |
| `internal/app/repository/account/setup.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; narrow interface to actual consumer contracts. |
| `internal/app/repository/account/status.go` | P4 | REVIEW / REFACTOR | Account tenant/project identity, version, metadata/status/setup and idempotency; narrow interface to actual consumer contracts. |
| `internal/app/repository/accountrole/accountrole.go` | P4 | REVIEW / REFACTOR | Tenant role membership, replacement and authority locks; narrow interface to actual consumer contracts. |
| `internal/app/repository/accountrole/constants/accountrole.query.go` | P4 | REVIEW / REFACTOR | Tenant role membership, replacement and authority locks; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/accountrole/constants/replacement.query.go` | P4 | REVIEW / REFACTOR | Tenant role membership, replacement and authority locks; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/accountrole/helpers/replacement.go` | P4 | REVIEW / REFACTOR | Tenant role membership, replacement and authority locks; keep resource-specific pure/query helpers and scope checks. |
| `internal/app/repository/accountrole/impl/accountrole.go` | P4 | REVIEW / REFACTOR | Tenant role membership, replacement and authority locks; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/accountrole/impl/replacement.go` | P4 | REVIEW / REFACTOR | Tenant role membership, replacement and authority locks; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/accountrole/replacement.go` | P4 | REVIEW / REFACTOR | Tenant role membership, replacement and authority locks; narrow interface to actual consumer contracts. |
| `internal/app/repository/approval/approval.go` | P4 | REVIEW / REFACTOR | Scoped request, integrity, decision/version and expiry; narrow interface to actual consumer contracts. |
| `internal/app/repository/approval/constants/approval.query.go` | P4 | REVIEW / REFACTOR | Scoped request, integrity, decision/version and expiry; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/approval/constants/read.query.go` | P4 | REVIEW / REFACTOR | Scoped request, integrity, decision/version and expiry; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/approval/helpers/search/config.go` | P4 | REFACTOR | Preserve scoped request search fields, expiry and pagination; validate generator support. |
| `internal/app/repository/approval/impl/approval.go` | P4 | REVIEW / REFACTOR | Scoped request, integrity, decision/version and expiry; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/approval/impl/read.go` | P4 | REVIEW / REFACTOR | Scoped request, integrity, decision/version and expiry; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/approval/read.go` | P4 | REVIEW / REFACTOR | Scoped request, integrity, decision/version and expiry; narrow interface to actual consumer contracts. |
| `internal/app/repository/approvalpolicy/constants/policy.query.go` | P4 | REVIEW / REFACTOR | Cutover/readiness and receipt binding; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/approvalpolicy/constants/readiness.query.go` | P4 | REVIEW / REFACTOR | Cutover/readiness and receipt binding; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/approvalpolicy/helpers/manifest.go` | P4 | REVIEW / REFACTOR | Cutover/readiness and receipt binding; keep resource-specific pure/query helpers and scope checks. |
| `internal/app/repository/approvalpolicy/impl/policy.go` | P4 | REVIEW / REFACTOR | Cutover/readiness and receipt binding; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/approvalpolicy/impl/readiness.go` | P4 | REVIEW / REFACTOR | Cutover/readiness and receipt binding; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/approvalpolicy/policy.go` | P4 | REVIEW / REFACTOR | Cutover/readiness and receipt binding; narrow interface to actual consumer contracts. |
| `internal/app/repository/authority/authority.go` | P4 | REVIEW / REFACTOR | Authority lock ordering, live actor rights and last-admin guards; narrow interface to actual consumer contracts. |
| `internal/app/repository/authority/constants/administrator.query.go` | P4 | REVIEW / REFACTOR | Authority lock ordering, live actor rights and last-admin guards; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/authority/constants/global.query.go` | P4 | REVIEW / REFACTOR | Authority lock ordering, live actor rights and last-admin guards; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/authority/guard.go` | P4 | REVIEW / REFACTOR | Authority lock ordering, live actor rights and last-admin guards; narrow interface to actual consumer contracts. |
| `internal/app/repository/authority/impl/administrator.go` | P4 | REVIEW / REFACTOR | Authority lock ordering, live actor rights and last-admin guards; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/authority/impl/authority.go` | P4 | REVIEW / REFACTOR | Authority lock ordering, live actor rights and last-admin guards; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/authority/impl/global.go` | P4 | REVIEW / REFACTOR | Authority lock ordering, live actor rights and last-admin guards; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/authorization/authorization.go` | P4 | REVIEW / REFACTOR | Effective active roles/permissions/features and project ownership; narrow interface to actual consumer contracts. |
| `internal/app/repository/authorization/helpers/snapshot.go` | P4 | REVIEW / REFACTOR | Effective active roles/permissions/features and project ownership; keep resource-specific pure/query helpers and scope checks. |
| `internal/app/repository/authorization/impl/authorization.go` | P4 | REVIEW / REFACTOR | Effective active roles/permissions/features and project ownership; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/authorization/snapshot.go` | P4 | REVIEW / REFACTOR | Effective active roles/permissions/features and project ownership; narrow interface to actual consumer contracts. |
| `internal/app/repository/capability/catalog.go` | P4 | REVIEW / REFACTOR | Project/tenant feature and permission catalog; narrow interface to actual consumer contracts. |
| `internal/app/repository/capability/constants/catalog.query.go` | P4 | REVIEW / REFACTOR | Project/tenant feature and permission catalog; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/capability/impl/catalog.go` | P4 | REVIEW / REFACTOR | Project/tenant feature and permission catalog; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/credential/credential.go` | P4 | REVIEW / REFACTOR | Hash only, account ownership and atomic credential changes; narrow interface to actual consumer contracts. |
| `internal/app/repository/credential/impl/credential.go` | P4 | REVIEW / REFACTOR | Hash only, account ownership and atomic credential changes; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/invitation/cooldown.go` | P4 | REVIEW / REFACTOR | Encrypted intent, claim/lease/cooldown/retry/suppression and redaction; narrow interface to actual consumer contracts. |
| `internal/app/repository/invitation/impl/audit.go` | P4 | REVIEW / REFACTOR | Encrypted intent, claim/lease/cooldown/retry/suppression and redaction; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/invitation/impl/cooldown.go` | P4 | REVIEW / REFACTOR | Encrypted intent, claim/lease/cooldown/retry/suppression and redaction; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/invitation/impl/delivery.go` | P4 | REVIEW / REFACTOR | Encrypted intent, claim/lease/cooldown/retry/suppression and redaction; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/invitation/impl/invitation.go` | P4 | REVIEW / REFACTOR | Encrypted intent, claim/lease/cooldown/retry/suppression and redaction; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/invitation/invitation.go` | P4 | REVIEW / REFACTOR | Encrypted intent, claim/lease/cooldown/retry/suppression and redaction; narrow interface to actual consumer contracts. |
| `internal/app/repository/ownership/ownership.go` | P4 | REVIEW / REFACTOR | Scoped resource ownership; narrow interface to actual consumer contracts. |
| `internal/app/repository/passwordtoken/impl/token.go` | P4 | REVIEW / REFACTOR | Purpose, hash, expiry, attempt count and generation/consumption; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/passwordtoken/token.go` | P4 | REVIEW / REFACTOR | Purpose, hash, expiry, attempt count and generation/consumption; narrow interface to actual consumer contracts. |
| `internal/app/repository/projectcatalog/constants/lifecycle.go` | P4 | REVIEW / REFACTOR | Project-owned catalog/entitlement/lifecycle and receipts; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/projectcatalog/constants/provision.go` | P4 | REVIEW / REFACTOR | Project-owned catalog/entitlement/lifecycle and receipts; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/projectcatalog/constants/query.go` | P4 | REVIEW / REFACTOR | Project-owned catalog/entitlement/lifecycle and receipts; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/projectcatalog/impl/lifecycle.go` | P4 | REVIEW / REFACTOR | Project-owned catalog/entitlement/lifecycle and receipts; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/projectcatalog/impl/projectcatalog.go` | P4 | REVIEW / REFACTOR | Project-owned catalog/entitlement/lifecycle and receipts; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/projectcatalog/impl/provision.go` | P4 | REVIEW / REFACTOR | Project-owned catalog/entitlement/lifecycle and receipts; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/projectcatalog/projectcatalog.go` | P4 | REVIEW / REFACTOR | Project-owned catalog/entitlement/lifecycle and receipts; narrow interface to actual consumer contracts. |
| `internal/app/repository/rbacprovision/constants/query.go` | P4 | REVIEW / REFACTOR | Tenant provisioning/idempotency/readiness; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/rbacprovision/impl/provision.go` | P4 | REVIEW / REFACTOR | Tenant provisioning/idempotency/readiness; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/rbacprovision/impl/readiness.go` | P4 | REVIEW / REFACTOR | Tenant provisioning/idempotency/readiness; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/rbacprovision/provision.go` | P4 | REVIEW / REFACTOR | Tenant provisioning/idempotency/readiness; narrow interface to actual consumer contracts. |
| `internal/app/repository/rbacprovision/readiness.go` | P4 | REVIEW / REFACTOR | Tenant provisioning/idempotency/readiness; narrow interface to actual consumer contracts. |
| `internal/app/repository/registry/constants/registry.query.go` | P4 | REVIEW / REFACTOR | Authoritative tenant/project registry mapping; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/registry/helpers/registry.go` | P4 | REVIEW / REFACTOR | Authoritative tenant/project registry mapping; keep resource-specific pure/query helpers and scope checks. |
| `internal/app/repository/registry/impl/registry.go` | P4 | REVIEW / REFACTOR | Authoritative tenant/project registry mapping; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/registry/registry.go` | P4 | REVIEW / REFACTOR | Authoritative tenant/project registry mapping; narrow interface to actual consumer contracts. |
| `internal/app/repository/role/catalog.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; narrow interface to actual consumer contracts. |
| `internal/app/repository/role/constants/lifecycle.query.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/role/constants/permissions.query.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/role/constants/role.query.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; consolidate parameterized SQL and constraint constants. |
| `internal/app/repository/role/draft_permissions.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; narrow interface to actual consumer contracts. |
| `internal/app/repository/role/helpers/draft.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; keep resource-specific pure/query helpers and scope checks. |
| `internal/app/repository/role/helpers/lifecycle.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; keep resource-specific pure/query helpers and scope checks. |
| `internal/app/repository/role/helpers/permissions.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; keep resource-specific pure/query helpers and scope checks. |
| `internal/app/repository/role/helpers/search/config.go` | P4 | REFACTOR | Keep role-persona relation join including tenant equality; verify cursor/sort and literal generator requirements. |
| `internal/app/repository/role/impl/catalog.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/role/impl/draft_permissions.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/role/impl/lifecycle.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/role/impl/metadata.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/role/impl/permissions.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/role/impl/role.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/role/impl/search.go` | P4 | REVIEW | Keep mandatory tenant SQL predicate, cursor and hydration; generated search only if scoped base query supported. |
| `internal/app/repository/role/impl/update.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/role/lifecycle.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; narrow interface to actual consumer contracts. |
| `internal/app/repository/role/metadata.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; narrow interface to actual consumer contracts. |
| `internal/app/repository/role/role.go` | P4 | REVIEW / REFACTOR | Role tenant scope, lifecycle, permissions, version and query hydration; narrow interface to actual consumer contracts. |
| `internal/app/repository/session/impl/session.go` | P4 | REVIEW / REFACTOR | Opaque hash, session/tenant generation, rotation/revoke and locking; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/session/impl/tenant.go` | P4 | REVIEW / REFACTOR | Opaque hash, session/tenant generation, rotation/revoke and locking; split by real repository operation, preserve transaction/locking and error translation. |
| `internal/app/repository/session/session.go` | P4 | REVIEW / REFACTOR | Opaque hash, session/tenant generation, rotation/revoke and locking; narrow interface to actual consumer contracts. |

## internal/app/routes (1)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/routes/http.go` | P2 | REFACTOR | Reconcile generated tiers and dedicated restricted groups; retain rate-limit paths and owner mux. |

## internal/app/services (126)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/services/account/account.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/account/helpers/lifecycle.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; extract only coherent pure helpers. |
| `internal/app/services/account/helpers/roles.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; extract only coherent pure helpers. |
| `internal/app/services/account/helpers/search_details.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; extract only coherent pure helpers. |
| `internal/app/services/account/impl/account.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/account/impl/guarded.go` | P6 | REVIEW | Trace all protected service calls; centralize route codes; retain direct-call authority even if decorator removed. |
| `internal/app/services/account/impl/onboarding.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/account/operations/get/get.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/account/operations/get/impl/get.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/account/operations/personprofile/profile.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/account/operations/roles/roles.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/account/operations/search/flows/search.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; keep typed operation state, no transport dependencies. |
| `internal/app/services/account/operations/search/search.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/account/operations/search/strategies/impl/search.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; retain typed strategy and supported annotations. |
| `internal/app/services/account/operations/search/strategies/strategy.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; retain typed strategy and supported annotations. |
| `internal/app/services/account/operations/setup/eligibility/eligibility.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/account/operations/setup/eligibility/proof.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/account/operations/setup/impl/normalized.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/account/operations/setup/setup.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/account/operations/transition/normalized.go` | P0 → P6 | FIX / SPLIT | Fix undefined SchoolDelegable with verified delegation semantics; retain authority locks, status/version and revoke/event transaction. |
| `internal/app/services/account/operations/update/impl/normalized.go` | P0 → P6 | FIX / SPLIT | Fix undefined SchoolDelegable; retain metadata authority, effective role checks, token invalidation and version/audit. |
| `internal/app/services/account/operations/update/update.go` | P6 | REVIEW / REFACTOR | Canonical scoped account lifecycle, Foundation references, idempotency, authority and event transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/accountrole/accountrole.go` | P5 | REVIEW / REFACTOR | Assignment scope, preview versus write, last-admin and full-set authority; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/accountrole/impl/accountrole.go` | P5 | REVIEW / REFACTOR | Assignment scope, preview versus write, last-admin and full-set authority; split operation implementation and inject typed collaborators. |
| `internal/app/services/accountrole/operations/preview/preview.go` | P5 | REVIEW / REFACTOR | Assignment scope, preview versus write, last-admin and full-set authority; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/accountrole/operations/replace/replace.go` | P5 | REVIEW / REFACTOR | Assignment scope, preview versus write, last-admin and full-set authority; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/approval/approval.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/approval/helpers/authority.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; extract only coherent pure helpers. |
| `internal/app/services/approval/helpers/integrity.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; extract only coherent pure helpers. |
| `internal/app/services/approval/helpers/lifecycle.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; extract only coherent pure helpers. |
| `internal/app/services/approval/helpers/read.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; extract only coherent pure helpers. |
| `internal/app/services/approval/helpers/resource.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; extract only coherent pure helpers. |
| `internal/app/services/approval/helpers/reviewer.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; extract only coherent pure helpers. |
| `internal/app/services/approval/helpers/state.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; extract only coherent pure helpers. |
| `internal/app/services/approval/helpers/visibility.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; extract only coherent pure helpers. |
| `internal/app/services/approval/impl/approval.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/approval/impl/authority.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/approval/impl/cancel.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/approval/impl/decision.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/approval/impl/effect.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/approval/impl/executor.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/approval/impl/read.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/approval/impl/resource.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/approval/impl/target.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; split operation implementation and inject typed collaborators. |
| `internal/app/services/approval/operations/cutover/gate.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/approval/operations/state/state.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/approval/read.go` | P5 | REVIEW / REFACTOR | Live authority, state transition, integrity/expiry, idempotent effect and transaction; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/authentication.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/errors.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/helpers/project.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; extract only coherent pure helpers. |
| `internal/app/services/authentication/helpers/secrets.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; extract only coherent pure helpers. |
| `internal/app/services/authentication/impl/activity.go` | P8 | REFACTOR | Centralize typed auth occurrence publication; preserve failed-login redaction and self visibility; explicit transaction. |
| `internal/app/services/authentication/impl/authentication.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/impl/onboarding.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/impl/recovery.go` | P7 | SPLIT | Split recovery/proof/eligibility/password/login/change password guards; preserve locks, purpose, consumption and non-enumeration. |
| `internal/app/services/authentication/operations/changepassword/changepassword.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/changepassword/impl/changepassword.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/exchange/exchange.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/exchange/impl/exchange.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/forgot/forgot.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/forgot/impl/forgot.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/logout/impl/logout.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/logout/logout.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/logoutall/impl/logoutall.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/logoutall/logoutall.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/me/impl/me.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/me/me.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/reauthenticate/impl/reauthenticate.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/reauthenticate/reauthenticate.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/reconciletenant/worker.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/refresh/refresh.go` | P7 | REVIEW / SPLIT | Preserve token rotation, generation, active account/session, revoke/expiry; document replay limitations. |
| `internal/app/services/authentication/operations/resetpassword/impl/resetpassword.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/resetpassword/resetpassword.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/revokesession/impl/revokesession.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/revokesession/revokesession.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/operations/sessions/impl/sessions.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; split operation implementation and inject typed collaborators. |
| `internal/app/services/authentication/operations/sessions/sessions.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authentication/strategies/normal/normal.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; retain typed strategy and supported annotations. |
| `internal/app/services/authentication/strategies/normal/operations/login/login.go` | P7 | REVIEW / SPLIT | Preserve email-only behavior, Argon2id verification, non-enumeration and session creation; no secrets in logs. |
| `internal/app/services/authentication/strategies/oidc/strategy.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; retain typed strategy and supported annotations. |
| `internal/app/services/authentication/strategies/strategy.go` | P7 | REVIEW / REFACTOR | Credential/proof/session security, non-enumeration and revocation; retain typed strategy and supported annotations. |
| `internal/app/services/authorization/authorization.go` | P5 | REVIEW / REFACTOR | Effective permission/project/tenant/feature evaluation; fail closed; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/authorization/impl/authorization.go` | P5 | REVIEW / REFACTOR | Effective permission/project/tenant/feature evaluation; fail closed; split operation implementation and inject typed collaborators. |
| `internal/app/services/authorization/operations/delegation/delegation.go` | P5 | REFACTOR | Preserve full old/new set authority and sorted delta; prove registration/project ownership; preview never executes. |
| `internal/app/services/authorization/operations/evaluate/evaluate.go` | P5 | REFACTOR | Keep active account/tenant/role/permission/feature and project registration checks; use generic session names and Core predicates. |
| `internal/app/services/authorization/operations/protect/protect.go` | P5 | REVIEW / REFACTOR | Effective permission/project/tenant/feature evaluation; fail closed; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/bootstrapadmin/operations/provision/admin.go` | P5 | REVIEW / REFACTOR | Controlled first admin provisioning, authority and idempotency; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/capability/capability.go` | P5 | REVIEW / REFACTOR | Registered project/tenant catalog and entitlement checks; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/capability/helpers/discovery.go` | P5 | REVIEW / REFACTOR | Registered project/tenant catalog and entitlement checks; extract only coherent pure helpers. |
| `internal/app/services/capability/impl/capability.go` | P5 | REVIEW / REFACTOR | Registered project/tenant catalog and entitlement checks; split operation implementation and inject typed collaborators. |
| `internal/app/services/credential/credential.go` | P7 | REVIEW / REFACTOR | Argon2id/hash handling and no secret logging; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/credential/helpers/password.go` | P7 | REVIEW / REFACTOR | Argon2id/hash handling and no secret logging; extract only coherent pure helpers. |
| `internal/app/services/credential/impl/credential.go` | P7 | REVIEW / REFACTOR | Argon2id/hash handling and no secret logging; split operation implementation and inject typed collaborators. |
| `internal/app/services/projectcatalog/operations/prepare/lifecycle.go` | P5 | REMOVED | Redundant forwarding functions removed; controller and repository use the canonical projectcatalog validators directly. |
| `internal/app/services/projectcatalog/operations/prepare/prepare.go` | P5 | REMOVED | Redundant forwarding functions removed; controller and repository use the canonical projectcatalog validators directly. |
| `internal/app/services/projectcatalog/operations/prepare/provision.go` | P5 | REMOVED | Redundant forwarding functions removed; controller and repository use the canonical projectcatalog validators directly. |
| `internal/app/services/rbacprovision/operations/cli/cli.go` | P5 | REVIEW / REFACTOR | Provisioning, cutover, readiness and idempotency; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/rbacprovision/operations/cli/helpers/input.go` | P5 | REVIEW / REFACTOR | Provisioning, cutover, readiness and idempotency; extract only coherent pure helpers. |
| `internal/app/services/registration/operations/invitation/approved.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/registration/operations/invitation/invitation.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/registration/operations/invitation/tenant.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/registration/operations/invitation/worker.go` | P6 | SPLIT | Separate claim/decrypt/eligibility/send/complete; preserve lease fencing, uncertainty and cancellation. |
| `internal/app/services/registration/operations/register/flows/register.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; keep typed operation state, no transport dependencies. |
| `internal/app/services/registration/operations/register/helpers/mail.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; extract only coherent pure helpers. |
| `internal/app/services/registration/operations/register/helpers/normalized.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; extract only coherent pure helpers. |
| `internal/app/services/registration/operations/register/normalized.go` | P6 | SPLIT | Canonical authorize/normalize/idempotency/Person resolve/persist intent chain; preserve authority and transaction. |
| `internal/app/services/registration/operations/register/person.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/registration/operations/register/register.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/registration/operations/resend/impl/normalized.go` | P0 → P6 | FIX / SPLIT | Fix undefined SchoolDelegable; preserve active scope, cooldown, approval and effective rights. |
| `internal/app/services/registration/operations/resend/resend.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/registration/registration.go` | P6 | REVIEW / REFACTOR | Registration/invitation eligibility, intent/proof, cooldown and provider reconciliation; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/registry/helpers/registry.batch.go` | P5 | REVIEW / REFACTOR | Authoritative identity/registry contract; extract only coherent pure helpers. |
| `internal/app/services/registry/impl/registry.go` | P5 | REVIEW / REFACTOR | Authoritative identity/registry contract; split operation implementation and inject typed collaborators. |
| `internal/app/services/registry/registry.go` | P5 | REVIEW / REFACTOR | Authoritative identity/registry contract; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/role/impl/audited.go` | P5 | REVIEW / REFACTOR | Lifecycle, draft/permission set authority and version; split operation implementation and inject typed collaborators. |
| `internal/app/services/role/impl/permissions.go` | P5 | REVIEW / REFACTOR | Lifecycle, draft/permission set authority and version; split operation implementation and inject typed collaborators. |
| `internal/app/services/role/impl/role.go` | P5 | REVIEW / REFACTOR | Lifecycle, draft/permission set authority and version; split operation implementation and inject typed collaborators. |
| `internal/app/services/role/impl/search.go` | P5 | REVIEW / REFACTOR | Lifecycle, draft/permission set authority and version; split operation implementation and inject typed collaborators. |
| `internal/app/services/role/operations/lifecycle/lifecycle.go` | P5 | REVIEW / REFACTOR | Lifecycle, draft/permission set authority and version; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/role/operations/search/search.go` | P5 | MOVED | Role search hydration belongs to the read operation helpers; separate helper-only search operation removed. |
| `internal/app/services/role/role.go` | P5 | REVIEW / REFACTOR | Lifecycle, draft/permission set authority and version; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/security/execution/account.go` | P5 | REVIEW / REFACTOR | Verified principal/execution and route policy; no bypass; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/security/impl/access.go` | P5 | REVIEW / REFACTOR | Verified principal/execution and route policy; no bypass; split operation implementation and inject typed collaborators. |
| `internal/app/services/security/operations/routepolicy/policy.go` | P5 | REFACTOR | Centralize route map/capability constants; deny unknown routes; preserve cutover and authoritative tenant check. |
| `internal/app/services/security/principal/principal.go` | P5 | REVIEW / REFACTOR | Verified principal/execution and route policy; no bypass; verify interface/operation ownership and remove redundant forwarding. |
| `internal/app/services/security/security.go` | P5 | REVIEW / REFACTOR | Verified principal/execution and route policy; no bypass; verify interface/operation ownership and remove redundant forwarding. |

## internal/app/strategies (3)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/strategies/command/bootstrapadmin/bootstrapadmin.go` | P1 | REVIEW / REFACTOR | Separate command responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/strategies/command/mailreconcile/mailreconcile.go` | P1 | REVIEW / REFACTOR | Separate command responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |
| `internal/app/strategies/command/rbacprovision/rbacprovision.go` | P1 | REVIEW / REFACTOR | Separate command responsibility; typed dependencies, constants, config or command wiring; preserve startup/migration/worker behavior. |

## internal/app/transport (3)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/transport/cookies/constants.go` | P7 | REVIEW / REFACTOR | Cookie transport only: preserve names, flags, path, expiry/clear behavior and CSRF/origin boundary. |
| `internal/app/transport/cookies/cookies.go` | P7 | REVIEW / REFACTOR | Cookie transport only: preserve names, flags, path, expiry/clear behavior and CSRF/origin boundary. |
| `internal/app/transport/cookies/impl/cookies.go` | P7 | REVIEW / REFACTOR | Cookie transport only: preserve names, flags, path, expiry/clear behavior and CSRF/origin boundary. |

## internal/app/validators (9)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/app/validators/account/account.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/validators/account/helpers/roles.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/validators/account/helpers/search.go` | P3 | REVIEW / REFACTOR | Preserve account contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/validators/account/impl/account.go` | P3 | REFACTOR | Review New versus NewNormalized; choose canonical validation owner; retain @Validator, search normalization and username rules. |
| `internal/app/validators/accountrole/accountrole.go` | P3 | REVIEW / REFACTOR | Preserve accountrole contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/validators/approval/search.go` | P3 | REVIEW / REFACTOR | Preserve approval contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/validators/role/helpers/search.go` | P3 | REVIEW / REFACTOR | Preserve role contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/validators/role/role.go` | P3 | REVIEW / REFACTOR | Preserve role contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |
| `internal/app/validators/role/search.go` | P3 | REVIEW / REFACTOR | Preserve role contract, tags, supported annotations and domain rules; avoid sensitive fields and duplicate normalization. |

## internal/resources/api (1)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/resources/api/openapi/v1/openapi.yaml` | P9 | VERIFY | Compare every route, schema, security, error and generated client with implementation; migrate intentional changes. |

## internal/resources/docs (6)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/resources/docs/engineering/architecture.md` | P9 | UPDATE | Reconcile actual implemented structure, security/ownership and verified API with this document; no stale claims. |
| `internal/resources/docs/engineering/first_admin_bootstrap.md` | P9 | UPDATE | Reconcile actual implemented structure, security/ownership and verified API with this document; no stale claims. |
| `internal/resources/docs/engineering/README.md` | P9 | UPDATE | Reconcile actual implemented structure, security/ownership and verified API with this document; no stale claims. |
| `internal/resources/docs/product/api_workflows.md` | P9 | UPDATE | Reconcile actual implemented structure, security/ownership and verified API with this document; no stale claims. |
| `internal/resources/docs/product/README.md` | P9 | UPDATE | Reconcile actual implemented structure, security/ownership and verified API with this document; no stale claims. |
| `internal/resources/docs/README.md` | P9 | UPDATE | Reconcile actual implemented structure, security/ownership and verified API with this document; no stale claims. |

## internal/resources/migrations (28)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/resources/migrations/000001_create_identity_schema.sql` | P0 | FIX | Destructive Up and Down confirmed; replace unsafe migration strategy, preserve full schema/history and refuse accidental data loss. |
| `internal/resources/migrations/202611180001_password_setup.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611180002_sessions.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611180003_identity_rebuild.sql` | P0 | REVIEW | Review tenant/username/token/invitation/session additions and destructive Down; reconcile with subsequent history. |
| `internal/resources/migrations/202611180004_rename_invitations.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611200001_setup_attempts.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260001_rbac_schema.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260002_tenant_rbac_provision_receipts.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260003_tenant_approval_schema.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260004_approval_audit.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260005_resource_audit.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260006_approval_policy_receipts.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260007_role_metadata_audit.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260008_registration_receipts.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260009_setup_token_version.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260010_account_metadata_audit.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260011_invitation_suppression.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260012_invitation_delivery_audit.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260013_invitation_uncertainty.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260014_recovery_token_version.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260015_retire_identity_audit.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611260016_retire_invitation_delivery_audit.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611280001_session_generation.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611280002_password_token_generation.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611280003_lifecycle_query_indexes.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/202611300001_project_capability_ownership.sql` | P0 → P5 | REVIEW | Preserve project ownership constraints; Down deletes project-owned permissions/features; document guarded rollback. |
| `internal/resources/migrations/202611300002_project_permission_provision_receipts.sql` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |
| `internal/resources/migrations/migrate.go` | P0 | REVIEW | Review exact Up/Down, schema dependencies, migration history and data preservation; validate in disposable PostgreSQL later. |

## internal/resources/resources.go (1)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/resources/resources.go` | P1 | REVIEW | Verify embed paths for migrations/templates; keep resource ownership and no runtime DDL. |

## internal/resources/templates (1)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/resources/templates/registration/password_setup.html` | P6 | REVIEW | Preserve mail template escaping and purpose-bound setup links; no token logging. |

## internal/resources/tests (65)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `internal/resources/tests/helpers/operatorfixture/fixture.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/lifecycle/lifecycle_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/account_lifecycle.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/account_metadata.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/administrator.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/approval_policy.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/approval_workflow_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/approval.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/approved_setup.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/capability.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/execution.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/rbac_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/recovery.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/registration.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/role_metadata.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/integration-test/rbac/tenant_sessions.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/mocks/operatordatabase/database.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/authentication/secrets_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/client/account/impl/account_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/client/invitation/impl/invitation_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/client/invitation/reconciliation_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/config/config_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/controller/session/restricted/impl/session_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/credential/password_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/events/helpers/scope_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/events/producers/account/impl/account_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/mappers/account/impl/account_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/registration/mail_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/repository/accountrole/helpers/replacement_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/repository/approvalpolicy/helpers/manifest_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/repository/authorization/authorization_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/repository/authorization/suite_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/account/impl/onboarding_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/account/operations/personprofile/profile_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/accountrole/operations/preview/preview_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/approval/helpers/authority_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/approval/helpers/lifecycle_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/approval/operations/cutover/gate_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/approval/operations/state/state_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/authentication/helpers/project_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/authentication/operations/reconciletenant/worker_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/authorization/authorization_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/authorization/operations/delegation/delegation_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/authorization/operations/evaluate/evaluate_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/authorization/operations/protect/protect_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/capability/helpers/discovery_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/rbacmigration/operations/cli/helpers/input_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/rbacmigration/operations/manifest/manifest_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/rbacmigration/operations/plan/plan_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/registration/operations/invitation/tenant_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/registry/registry_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/role/operations/lifecycle/lifecycle_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/role/role_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/security/execution/project_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/services/security/operations/routepolicy/policy_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/strategies/command/bootstrapadmin/bootstrapadmin_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/strategies/command/mailreconcile/mailreconcile_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/strategies/command/rbacmigrate/rbacmigrate_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/validators/account_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/validators/accountrole/accountrole_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/validators/principal_tenant_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/validators/role/role_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/validators/role/search_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/validators/roles_authorization_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |
| `internal/resources/tests/unit-test/validators/roles_test.go` | P10 | DEFER / ALIGN | Review existing fixture and imports when its owner changes; later add assertions and measured coverage; no new tests during architecture. |

## main.go (1)

| Baseline path | Phase | Proposed action | Review / completion requirement |
|---|---|---|---|
| `main.go` | P1 | REVIEW | Keep typed Bootstrap; trace invitation delivery and tenant reconciler public entrypoints; relocate implementation behind explicit contracts. |

## Implementation record

Record actual inspected path, disposition (retained / modified / moved / deleted), replacement path if applicable, commit, verification result and remaining blocker. Do not mark a row completed solely because its phase has been started. New files need corresponding inventory entries. Tests remain deferred except necessary contract/import alignment.

## Project catalog route migration

The four existing restricted capability routes now use `controller/projectcatalog/restricted/projectcatalog.go` with `@Routes /capabilities`. Bootstrap injects the catalog, lifecycle and provision interfaces into one controller. Generated registration replaces the manual mux registration; the exact public client path constants and workload ownership checks remain in the handler. Generation and compile verification are pending CI. The baseline inventory remains historical.

## Project catalog validation ownership

Removed the three pass-through files in `services/projectcatalog/operations/prepare`. The restricted controller and project catalog repository operations already consume the canonical `validators/projectcatalog` package; their import aliases now identify validation explicitly. Workload checks, capability checks, tenant scope, normalization, receipt and transaction behavior remain in their original owners. Branch-wide build and annotation checks remain pending CI.

## Role read and setup proof ownership

Role search hydration and cursor encoding now belong to `role/operations/read/helpers`; the standalone helper-only search package was removed. The account setup `ProofRunner` contract remains in eligibility, while its concrete guard moves to `eligibility/impl`; bootstrap constructs the implementation directly. Existing authorization and proof admission behavior is unchanged. Full generation and compilation remain pending CI.

## Final architecture closure — compilation and formatting repair

Latest failed CI at `d032bbcf` reported an unused permission import in account transition, two stale preview helper references in approval assignment validation, and a formatting diff in route policy rules. This batch removes the unused import, points both validation calls directly to the preview helpers, and applies the six-line formatting patch reported by CI. No policy or domain behavior changed. New CI must verify compilation and formatting before further structural changes.

## Final structural closure

Moved concrete approval cutover gate/executor and protected-route policy into their respective `impl` packages; kept their consumed interfaces and canonical route rules in the owning packages. Bootstrap and known existing tests now use the implementation constructors directly. No forwarding constructors retained. Approval state and authorization evaluation remain pure packages with cohesive transition/decision ownership; no new abstractions added for folder symmetry. Compile and formatting verification are required before architecture closure.

## Final architecture validation — Batch 3

Evidence: commit `96765a2f8f7110497665bc9d3f3c0736482f8f3a`, Identity architecture run [47527774667](https://github.com/yashrdrdeveloper/grovehub-school-erp/actions/runs/47527774667) (both jobs passed), platform command run [47527774602](https://github.com/yashrdrdeveloper/grovehub-school-erp/actions/runs/47527774602) (generation and executable compilation passed). These verify production compilation and formatting, not runtime behavior or complete test coverage.

| Boundary | Validation | Remaining verification |
|---|---|---|
| Bootstrap and dependency composition | Reviewed build, dependencies, config, repository and service graph: typed dependencies, schema readiness before workers, shared authority locker, source-bound Audit producer. | Startup/rollback runtime tests deferred. |
| Restricted catalog | Reviewed controller request checks and canonical ownership validator; four annotated route suffixes match the public projectcatalog path constants; strict POST, no query, workload ownership before bounded decoding. | Runtime route parity and negative cases deferred. |
| Protected routes | Route policy and cutover compile with interface-based composition; generated route and platform builds pass. | Full authorization and tenant isolation matrix deferred. |
| Transactions | Reviewed authority lock transaction implementation and invitation worker claim, tenant lock, suppression and retry flow. | Database concurrency, fencing and rollback tests deferred. |
| External service contracts | Bootstrap compiles against Foundation person, Audit producer, Integration connection and Infrastructure event store; Registry state lookup is explicitly injected. | Runtime provider and cross-service contract tests deferred. |
| Generated code | Annotation inventory and generation passed; 11 @Routes, 4 @Mapper, 7 @Repository, 14 @Service occurrences in the maintained source inventory. | Full external OpenAPI/client parity not established by the Identity build. |
| Removed packages | Added CI gate rejecting imports of retired projectcatalog prepare and role search packages across tracked backend Go source, including existing tests. | New gate must pass CI; other stale symbols are covered only insofar as packages are compiled. |

Scope frozen: no further discretionary structural cleanup. Full baseline file disposition reconciliation and final verification record remain Batch 4. The historical 464-row inventory has not been exhaustively reconciled; do not infer per-file completion from this targeted validation. Tests and coverage remain P10; existing platform operator coverage was failing before Batch 2 and must be reported separately.

## Final architecture closure — Batch 4

- [Path reconciliation](identity-refactor-path-reconciliation.md) records all 464 baseline paths and 365 newly introduced paths against the reviewed commit `0e1f93a0d436787b1e9c31a08fdb02123824f8c2`. This closes the mechanical inventory reconciliation, not the outstanding per-file semantic review.
- Identity formatting passed in run [47527913729](https://github.com/yashrdrdeveloper/grovehub-school-erp/actions/runs/47527913729). Its new retired-import guard caught a single stale RBAC integration fixture import, now corrected to the read helpers and injected role mapper. Generation and independent build were skipped in that run; the preceding run 47527774667 passed both.
- Platform annotation generation and executable compilation passed in run [47527913813](https://github.com/yashrdrdeveloper/grovehub-school-erp/actions/runs/47527913813); its relocated operator coverage gate failed. Independent project backends and shared library workflows passed on the reviewed commit.
- Final production architecture CI must pass on this closure commit. Full file-level semantic review, external OpenAPI parity, existing test compilation, runtime authorization/transaction/security verification, and the 100% measured coverage target are not certified. Existing tests may require additional caller alignment as part of P10.
- Structural scope is frozen; do not reopen discretionary restructuring. Fix only concrete verified defects. Merge requires explicit approval and disclosure of remaining verification gates.

## Final CI verification

At `d13a40f36c5fb3213561b2848073631c42191fd1`, [Identity architecture](https://github.com/yashrdrdeveloper/grovehub-school-erp/actions/runs/47528444489) passed formatting, retired-import guard, annotation generation and production compilation. Independent project backends and shared library release candidates passed. [Platform command CI](https://github.com/yashrdrdeveloper/grovehub-school-erp/actions/runs/47528444329) passed generation, executable compilation and entry-point coverage, but its relocated operator coverage was 258/259 statements (99.61%). The sole reported uncovered statement is Audit storage's production inspection adapter. A focused missing-database test is added to close that existing gate without changing production behavior or broadening Identity structural scope. The new CI result remains to be verified. Identity P10 coverage and behavioral verification remain separate.
