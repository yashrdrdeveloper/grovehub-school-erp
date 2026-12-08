# Platform Validator Refactor Inventory

**Reviewed baseline:** `5b24ff5ac6d428862cbf186cb79dda3d380a267b` (`DTO Refactored`)
**Branch:** `refactor-next`
**Status:** implementation advanced; phase is **not complete**. This report records implemented package moves, operation wiring and verification status while preserving the remaining gaps.

## Current implementation batch (uncommitted)

- Identity Role: moved draft/update/search/ID behavior into `helpers/`, assembled typed rules and search transformation in `impl/`, and moved input error identities to `internal/app/errors/role.go`. Bootstrap and operation callers now use the concrete validator.
- Identity AccountRole: moved Replace/Get/Preview behavior into `helpers/` and `impl/`; Get and Preview operations now process the DTO rules and consume normalized output. Approval assignment normalization reuses the same helper behavior.
- Identity Approval: moved persisted policy checks and search query construction out of the resource root into `helpers/`; rule/query contract remains in `approval.go` and `impl/`. Database and transaction policy remains in its service/repository owner.
- Identity Project Catalog: moved preparation, lifecycle, provisioning and workload-scope helpers under `helpers/`, added a contract and concrete adapter in `impl/`, and updated repository/controller call sites. These are project-context transformations and trusted ownership checks; typed request rule coverage remains incomplete.
- Integration Mail Reconciliation: moved Search callbacks under resource `helpers/`, added the interface and implementation, and composed the validator into the reconciliation operation.
- Integration provider Mail: moved Send rules under `validators/send/{impl,helpers,constants}`, moved the canonical invalid-input error to the Integration error owner, and updated Gmail/Outlook/MIME/test callers.
- Audit Events: moved the invalid-event definition to the Audit error owner; added typed envelope `ValidationRules` and moved payload canonicalization and validation to helpers. Raw JSON decoding remains an explicit transformation.
- Registry Project/Tenant/Workload: root files now contain contracts only; constructors/rule assembly are under `impl/`, callback logic under resource `helpers/`, and workload lifetime limits under `constants/`. Services, bootstrap, client validation and unit tests now use the new APIs.

A root-source census after these moves found exactly one maintained `.go` file in each resource directory across all six services and provider Mail. Shared `validators/helpers` and `validators/constants` directories are intentionally separate. This structural check does not close the phase: outstanding typed operations, DTO annotations and ingress/security parity work remain listed below.

## Source census and change counts

The reviewed baseline contained 84 maintained validator-related Go sources (including provider-owned mail). The current tree contains 108: Foundation 14, Identity 41, Infrastructure 2, Integration 10 (6 service validator files and 4 provider-owned files), Audit 30, Registry 11. This count covers maintained files inside service validator trees plus provider-owned Mail validators; service error-owner files outside those trees are tracked separately. Existing DTO refactor work at the baseline remains preserved.

The following manifest enumerates every validator source in the current tree. File roles are grouped by resource directory; the `impl` files assemble rule values, resource `helpers` provide pure callbacks or type-changing transformations, `constants` and `errors` own validation policy data, and root files expose validator contracts. Items specifically changed in this phase are called out in the service matrix below.

### Foundation — 14 files

```text
internal/app/validators/person/constants/fields.go
internal/app/validators/person/constants/limits.go
internal/app/validators/person/helpers/contacts.go
internal/app/validators/person/helpers/cursor.go
internal/app/validators/person/helpers/errors.go
internal/app/validators/person/helpers/gid.go
internal/app/validators/person/helpers/requests.go
internal/app/validators/person/helpers/search.go
internal/app/validators/person/helpers/search_fields.go
internal/app/validators/person/impl/create.go
internal/app/validators/person/impl/person.go
internal/app/validators/person/impl/search.go
internal/app/validators/person/impl/update.go
internal/app/validators/person/person.go
```

`impl/create.go` and `impl/update.go` assemble existing Create, Resolve and Update rules. Contact normalization/uniqueness, DTO error mapping, GID conversion, and search cursor/query conversion remain Foundation-owned callbacks and transformations. `NormalizeSearch` returns a query and cursor payload, so it is intentionally not modeled as a same-type `ValidationRules` callback. Get/Deactivate coverage and the full body/client/controller ingress matrix were not completed in this phase.

### Identity — 41 files

```text
internal/app/validators/account/account.go
internal/app/validators/account/constants/validation.go
internal/app/validators/account/helpers/roles.go
internal/app/validators/account/helpers/search.go
internal/app/validators/account/impl/account.go
internal/app/validators/account/impl/create.go
internal/app/validators/account/impl/search.go
internal/app/validators/account/impl/username.go
internal/app/validators/accountrole/accountrole.go
internal/app/validators/accountrole/constants/limits.go
internal/app/validators/accountrole/helpers/get.go
internal/app/validators/accountrole/helpers/preview.go
internal/app/validators/accountrole/helpers/replace.go
internal/app/validators/accountrole/impl/accountrole.go
internal/app/validators/accountrole/impl/get.go
internal/app/validators/accountrole/impl/preview.go
internal/app/validators/accountrole/impl/replace.go
internal/app/validators/approval/approval.go
internal/app/validators/approval/helpers/policy.go
internal/app/validators/approval/helpers/search.go
internal/app/validators/approval/impl/approval.go
internal/app/validators/constants/search.go
internal/app/validators/projectcatalog/constants/validation.go
internal/app/validators/projectcatalog/helpers/lifecycle.go
internal/app/validators/projectcatalog/helpers/ownership.go
internal/app/validators/projectcatalog/helpers/prepare.go
internal/app/validators/projectcatalog/helpers/provision.go
internal/app/validators/projectcatalog/impl/projectcatalog.go
internal/app/validators/projectcatalog/projectcatalog.go
internal/app/validators/role/constants/limits.go
internal/app/validators/role/helpers/draft.go
internal/app/validators/role/helpers/metadata.go
internal/app/validators/role/helpers/normalize.go
internal/app/validators/role/helpers/search.go
internal/app/validators/role/helpers/search_query.go
internal/app/validators/role/impl/create_draft.go
internal/app/validators/role/impl/id.go
internal/app/validators/role/impl/role.go
internal/app/validators/role/impl/search.go
internal/app/validators/role/impl/update_metadata.go
internal/app/validators/role/role.go
```

Account create/update rules remain in place. Role draft/update metadata and query transformation now live under `role/{helpers,impl}` with input errors in the Identity error owner. AccountRole Replace/Get/Preview use resource helpers and implementation rule assembly; Get and Preview service boundaries now process the rules. Approval policy and search logic moved under `approval/helpers`, with search assembly in `impl`. Project Catalog helpers moved under `projectcatalog/helpers` and a resource contract/implementation was added, but its context-dependent transformations are not yet typed `ValidationRules`. Authentication, registration, broader account operations, approval operation request rules, project-catalog typed rules, and exhaustive ingress tracing remain open.

### Infrastructure — 2 files

```text
internal/app/validators/messaging/impl/messaging.go
internal/app/validators/messaging/messaging.go
```

`EventRules` is processed at repository enqueue ingress. Topic, ID and payload checks and `ErrInvalidMessage` remain Infrastructure-owned. The durable event DTO remains the canonical Core event alias.

### Integration — 10 files including provider-owned validation

```text
internal/app/validators/connection/connection.go
internal/app/validators/connection/helpers/gid.go
internal/app/validators/connection/impl/connection.go
internal/app/validators/mailreconciliation/helpers/search.go
internal/app/validators/mailreconciliation/impl/mailreconciliation.go
internal/app/validators/mailreconciliation/mailreconciliation.go
internal/app/providers/mailprovider/validators/send/constants/limits.go
internal/app/providers/mailprovider/validators/send/helpers/validation.go
internal/app/providers/mailprovider/validators/send/impl/send.go
internal/app/providers/mailprovider/validators/send/send.go
```

Connection Create/Pair rules remain in place. Provider Send rules now follow `validators/send/{send.go,impl,helpers,constants}`; Gmail, Outlook and the independently callable MIME builder use the canonical rule implementation. Reconciliation Search now follows the resource contract/implementation/helpers shape and is composed into its service operation. The controller's strict JSON, workload authorization, no-store response, size limit, timeout and HTTP mapping remain. OAuth and other connection operations, all direct caller paths, and the complete provider call graph still need a final ingress audit.

### Audit — 30 files

```text
internal/app/validators/activity/activity.go
internal/app/validators/activity/constants/search.go
internal/app/validators/activity/helpers/fields.go
internal/app/validators/activity/helpers/normalize.go
internal/app/validators/activity/helpers/request.go
internal/app/validators/activity/helpers/search.go
internal/app/validators/activity/impl/activity.go
internal/app/validators/events/constants/errors.go
internal/app/validators/events/constants/limits.go
internal/app/validators/events/constants/patterns.go
internal/app/validators/events/events.go
internal/app/validators/events/helpers/envelope.go
internal/app/validators/events/helpers/occurrence.go
internal/app/validators/events/helpers/tokens.go
internal/app/validators/events/impl/events.go
internal/app/validators/helpers/identity.go
internal/app/validators/helpers/text.go
internal/app/validators/projectactivity/constants/validation.go
internal/app/validators/projectactivity/helpers/validation.go
internal/app/validators/projectactivity/impl/project_activity.go
internal/app/validators/projectactivity/project_activity.go
internal/app/validators/receipt/constants/validation.go
internal/app/validators/receipt/helpers/validation.go
internal/app/validators/receipt/impl/receipt.go
internal/app/validators/receipt/receipt.go
internal/app/validators/replay/constants/validation.go
internal/app/validators/replay/helpers/errors.go
internal/app/validators/replay/helpers/validation.go
internal/app/validators/replay/impl/replay.go
internal/app/validators/replay/replay.go
```

Activity, ProjectActivity, Receipt and Replay retain their typed rule factories. Events now exposes typed envelope `ValidationRules`; raw JSON decoding remains explicit, while payload canonicalization and typed checks live in helpers. The InvalidEvent identity moved to `internal/app/errors`. Strict payload canonicalization, scope/security order, and every direct controller/client/worker ingress have not all been independently traced.

### Registry — 11 files

```text
internal/app/validators/helpers/version.go
internal/app/validators/project/helpers/validation.go
internal/app/validators/project/impl/project.go
internal/app/validators/project/project.go
internal/app/validators/tenant/helpers/validation.go
internal/app/validators/tenant/impl/tenant.go
internal/app/validators/tenant/tenant.go
internal/app/validators/workload/constants/limits.go
internal/app/validators/workload/helpers/validation.go
internal/app/validators/workload/impl/workload.go
internal/app/validators/workload/workload.go
```

Project and Tenant Get/Create/Status operations and Workload Create/Get/Status/Key/RevokeKey/Grant/RevokeGrant now follow contract-only roots with rule assembly in `impl` and callbacks in resource `helpers`. Constructors are used by services/bootstrap and validator tests. Workload public-key byte decoding remains an explicit transformation; shared primitive predicates remain in resource helpers. Expected-version boundaries remain shared within Registry and tested at 0, -1, 1, `MaxInt64-1` and `MaxInt64`. DTO annotation adoption and deeper validation/error mapping review remain open.

## Operation and ingress status

| Owner | Current canonical path | Status and remaining gap |
| --- | --- | --- |
| Foundation | `CreateRules`, `ResolveRules`, `UpdateRules`; service strategy processing | Search is a typed query transformation. Get/Deactivate rules and full direct-client/controller ingress evidence remain open. |
| Identity Account | `CreateRules`, `UpdateRules`; registration and update helpers call `Process` | Setup/Get/Search/Roles and authentication/registration operations still need explicit operation classification and validation wiring. |
| Identity AccountRole | `ReplaceRules`; preview and approval assignment helper call `Process` | Get/Preview/Replace actual HTTP/client boundaries and authorization/error mapping need full audit. |
| Identity Role | `CreateDraftRules`, `UpdateMetadataRules`; metadata operation calls `Process` | Create/Update/Preview/Get/Search and direct client ingress remain incomplete; query normalization remains a transformation. |
| Identity Approval | Search query normalizer; policy callback | Typed Get/Search/Lifecycle/Permission/Assignment/Decision/Version request rules are not complete. Persisted policy and transactional/domain checks must remain in their owning layers. |
| Identity Project Catalog | Existing prepare/provision/lifecycle and trusted ownership helpers | No complete typed rule contract or ingress matrix yet. Ownership checks remain explicit and trusted. |
| Infrastructure | `EventRules`; repository `Enqueue` calls `Process` before scope binding and persistence | Event publication/outbox/worker/consumer paths need a complete side-effect and replay boundary audit. |
| Integration Connection | `CreateRules` and `PairRules`; existing strategies call `Process` | OAuth/Test/Watch and typed client ingress require final per-operation classification. |
| Integration Mail Provider | `SendRules`; Gmail/Outlook and MIME builder call `Process` | MIME independently retains a guard; full nested call-chain review remains open. |
| Integration Reconciliation | `SearchRules`; direct service operation calls `Process` | Controller security/transport pipeline is preserved; direct-client/controller parity tests need fuller coverage. |
| Audit Activity/ProjectActivity/Receipt/Replay | Existing typed rule factories processed by service strategies | Verify each direct ingress and event integrity ordering; no policy changes made. |
| Audit Events | Typed validator plus raw envelope decoder/transformation | Exact ordering across raw decode, typed validation, canonicalization and consumer acknowledgement still needs comprehensive audit. |

No generic `@Validator` runtime registry was added. `@Validator` remains metadata in this toolchain; build generation did not establish a new DI mechanism. No service-specific validation policy was moved into Core or another service.

## Core annotation findings and changes

- Runtime validation supported `valid`, `nonnull`, `required`, `notblank`, `notempty`, `uuidv7`, `maxrunes`, numeric `min`/`max`, and `trim`/`uuidv7` normalization. `@Size max=N` is rune count; it does not express byte or collection limits.
- Integer constraints used `float64`, making boundaries near `MaxInt64`/`MaxUint64` imprecise. Runtime now parses and compares signed and unsigned integer literals at the field's exact bit width; invalid, negative unsigned and overflow bounds fail as invalid declarations. Float fields retain float parsing/comparison.
- `@NotEmpty` was runtime-supported but absent from the comment/tag checker and catalog status. The checker now requires `validate:"notempty"`; its catalog entry is marked Pilot/TAG+CHECK. Tests cover present/absent directives.
- Core annotation runtime/checker tests cover numeric extremes and adopted comment/tag consistency. No new tag was added to a service DTO in this batch. Email, phone, pattern, UUID-any-version, byte-length, slice-count, OneOf, UniqueItems and conditionals remain custom checks unless existing behavior is exactly equivalent.
- Full focused tests run through `make backend-test`; nested traversal, PATCH tri-state, immutable inputs, and all `Process` ordering/error-mapping cases were existing Core tests and were rerun. More specific newly introduced annotation parity cases beyond the numeric/checker additions remain unimplemented.

## Error ownership and dependency changes

- Integration's canonical `ErrInvalidConnection` now lives in its Integration error constants owner. The legacy service helper and service implementation keep aliases to the same error identity. Validator code no longer imports the service helper.
- Identity's `ErrInvalidAssignment` now has one Identity-owned error definition. The repository's existing name remains an alias to preserve `errors.Is` behavior; AccountRole validators no longer import the repository contract for that input error.
- Registry's version predicate is shared only within Registry. No cross-service validator dependency or shared-library service policy was introduced.

## Verification

All commands below ran locally against the final implementation tree; no CI run or live production database was used.

| Command | Result |
| --- | --- |
| `make backend-build` | Pass; annotation generation, overlays and Platform build completed. |
| `make backend-test` | Pass; full backend module test graph, including Core annotation, service, provider, Registry schema and validator tests. |
| `make backend-lint` | Pass; formatting lint, Platform import architecture and Identity architecture consistency. |
| `make school-backend-build && make school-backend-test` | Pass. |
| `make internal-backend-build && make internal-backend-test` | Pass. |
| `make platform-lib-test` | Pass. |
| `backend/deployment/check-project-dependencies.sh` from Platform, Core, Platform library, School and Internal Tool roots | Pass. The first Platform attempt raced with generation and could not find a generated suite; rerun after generation passed. All other module checks passed first try. |
| `git diff --check` | Pass. |

Registry schema integration tests passed as part of `make backend-test`; no schema, migration, repository ownership, database transaction or public API changes were made. No dedicated live database ownership test was available or run.

## Remaining work before closing the phase

This phase must remain open until the following are implemented and evidenced:

1. Complete Identity Approval operation rules and map each external request path while keeping DB-dependent authority, lifecycle, reviewer, and concurrency policy outside generic callbacks.
2. Add typed Identity Project Catalog preparation/provision/lifecycle request rules while retaining mandatory workload/capability/project ownership checks.
3. Inventory and wire actual Authentication and Registration operation validators without altering secret handling, anti-enumeration, rate limiting, or invitation lifecycle.
4. Complete Foundation Get/Deactivate and all six services' operation-by-operation HTTP/direct-client/worker ingress and trusted-scope matrix.
5. Finish Infrastructure publish/outbox/replay/consumer side-effect coverage and Integration OAuth/Test/Watch/reconciliation/provider ingress parity.
6. Verify Audit raw-event ordering, direct callers, scope/error mapping and rejected-input acknowledgement behavior against the required cases.
7. Complete the plan's file-by-file behavior review and tests for PATCH, byte/rune distinctions, authorization ordering, invalid-input side effects and exact before/after rejection parity. The path manifest above is a census, not evidence that each of the 84 baseline files received a full semantic diff review.

Registry mapper annotation cleanup remains a later Mapper phase, not a validator blocker. No unrelated refactor, migration or public API change was made.


## Latest batch verification

- `make backend-build`: pass, including annotation generation, overlay creation and Platform compilation.
- `make backend-test`: pass for the Platform backend test graph.
- `make backend-lint`: pass; formatting lint, service import boundaries and Identity architecture check passed.
- `make school-backend-build && make school-backend-test`: pass.
- `make internal-backend-build && make internal-backend-test`: pass.
- `make platform-lib-test`: pass.
- `backend/deployment/check-project-dependencies.sh` from Platform, Core, Platform library, School and Internal Tool module roots: pass on retry after generated suite files were present. The first Platform attempt raced with generation/cleanup and could not find a generated suite.
- `git diff --check`: pass after the final documentation and package-name edits.
- Validator root source check: pass after renaming Audit's `projectactivity/project_activity.go` contract file to `projectactivity/projectactivity.go`; every validator resource root and provider Mail root now has one contract file only.

The Validator phase remains open. Authentication/Registration, several Identity operations, Foundation Get/Deactivate, broader Integration operations and full ingress/security parity still require implementation and verification.
