# Phase 2 — Backend refactoring audit and execution plan

Status: PLANNED (branch phase2-refactor; baseline 2038028). This is a work plan, not evidence of completed refactoring, builds or tests.

Companion: [Remaining architecture implementation plan](ARCHITECTURE_PLAN.md). Read this refactoring plan first. Do not start new architecture functionality until the structural gate below is accepted.

## 1. Objective and governing references

Refactor every maintained file of all six Platform services, with dependency changes in Core, Platform libraries and launcher as required. Establish a consistent resource-first architecture before implementing new behavior. Foundation Person creation, validators and events are useful initial examples, not exemptions from review.

Normative references:
- [Backend standard](../../../../docs/engineering/backend/backend.md)
- [Patterns and operations](../../../../docs/engineering/backend/patterns.md)
- [Annotation contract](../../../../docs/engineering/backend/annotation.md)
- [Persistence](../../../../docs/engineering/backend/persistence.md)
- [API conventions](../../../../docs/engineering/backend/api.md)
- [Events](../../../../docs/engineering/backend/events.md)
- [Providers](../../../../docs/engineering/backend/providers.md)

The user review additionally requires resource-owned query constants, consistent filenames, typed DTO boundaries, one HTTP registration entry per HTTP service, repository-owned readiness, generic Audit, meaningful chains/strategies, shared technical utilities and readable formatting. Apply these requirements throughout all services, not only to the example Audit code.

The application is pre-production; do not preserve obsolete aliases, routes, configurations or duplicate implementations merely for compatibility. Update all actual consumers atomically. Do not delete a live contract, schema invariant, security check, event receipt, or migration simply because it is inconvenient. Review migration dependencies and local reset implications before any destructive schema rewrite; do not assume an existing database is disposable.

## 2. Execution order and gates

| Stage | Scope | Gate |
| --- | --- | --- |
| R0 | Complete read-only, file-by-file inventory of the six services and affected libraries; classify findings | Every tracked maintained file classified, actual paths and references recorded |
| R1 | Core utilities, HTTP/error constants, Platform authorization contracts and dependency direction | One owner for each shared technical capability; consumer migration plan |
| R2 | Foundation reference implementation | Repositories, operations, validators, DTOs, events, routes and bootstrap conform |
| R3 | Registry | Real clients separated from shared authorization; live verification behavior preserved |
| R4 | Infrastructure | Messaging persistence, provider, workers, outbox and replay conform |
| R5 | Audit | Generic audit boundary, resource-owned persistence, validation, controllers and operations conform |
| R6 | Integration | Provider contracts, OAuth, connection, MIME, delivery, watch and reconciliation conform |
| R7 | Identity | All resources, approval and security flows, repositories and event producers conform |
| R8 | Cross-service consumers, launcher and project wiring; formatting and obsolete paths | No stale imports, duplicate public facades or untracked paths in structural review |
| R9 | Final structural audit and documentation reconciliation | All findings closed or explicitly approved exceptions; architecture plan may begin |
| V | Separate verification after structural and architecture work | Generation, compilation, tests, coverage and CI explicitly reported |

Stages R0–R9 are architecture/refactoring work, not test-writing phases. Keep existing test sources and references coherent when moving production packages. Defer execution of generation, builds, tests and coverage as requested; never report those as passing. Format maintained Go sources with gofmt during the refactor where a suitable runtime is available. If tooling is unavailable, record formatting as unverified, not complete. Do not hand-edit generated outputs to hide broken contracts; update generator inputs and record required regeneration.

### R0: Audit procedure (mandatory before modifying a component)

1. Pin the branch head and recursively enumerate tracked files. Include all main/client/internal app/resources, configuration, scripts, annotations, migrations, docs and tests. Exclude generated/vendor artifacts from manual style refactoring but inventory their generation ownership.
2. Read every maintained file, including small helpers, rather than sampling only main.go or large implementations. Inspect imports and references across services, Platform launcher, shared libraries and application clients.
3. Classify each file by owner and layer. Identify actual behavior, contracts, side effects, authorization, persistence and event invariants.
4. Record findings with a stable ID, exact path, symbol, guideline, impact, proposed action, dependencies and completion criteria. Group identical findings but retain per-file coverage.
5. Choose atomic changes per resource or operation; modify all affected imports/wiring in the same batch. Do not invent empty directories or move code without a clear responsibility.
6. Re-read changed source and affected callers; compare before/after behavior and structural invariants. Record changed paths, commit and unresolved issues. Proceed to the next resource only after review.
7. At R9 re-enumerate the entire current tree, review additions and verify no unreviewed maintained files remain. A plan, partial listing or commit alone does not establish compliance.

Finding severity: P0 security/ownership/data integrity/dependency violation; P1 architecture/SRP/contracts/duplicated policy; P2 naming, formatting or documentation. Resolve P0 first within the component; if a semantic redesign is needed, place it in the architecture plan and preserve fail-closed behavior now.

## 3. Canonical resource-first structure

Use only applicable folders; no speculative scaffolding.

```text
services/<service>/
  main.go
  client/
    client.go                         # aggregate facade only where multiple real clients exist
    <resource>/<resource>.go          # typed public client + DTO contracts
  internal/
    app/
      bootstrap/{bootstrap.go,impl/}  # build, runtime, client, repository, services, routes, events, workers as needed
      config/
      constants/{error,capability,keys,...}/
      controller/<resource>/<access>/{<resource>.go,impl/,helpers/,constants/}
      dto/<resource>/{request.go,response.go,params.go,...}
      entity/<entity>.go
      events/{producers,consumers}/<resource>/
      mappers/<resource>/{<resource>.go,impl/}
      repository/<resource>/{<resource>.go,impl/,constants/query/,helpers/}
      routes/http.go
      services/<resource>/{<resource>.go,impl/,operations/,helpers/,constants/}
      validators/<resource>/{<resource>.go,impl/,helpers/,constants/}
      providers/                     # generic provider engine / capability contracts
      externalService/               # vendor adapters (current guideline spelling)
      client/<resource>/impl/        # generated client wiring
    resources/{api,docs,migrations,tests}/
```

Name Go packages in lower case. Use consistent resource filenames, e.g. projectactivity/projectactivity.go rather than activity.go when the resource is project activity. Prefer conventional Go file naming and gofmt, not mixed-case package names. If adopting a new naming convention such as externalservice, make the guideline and every consumer change together; do not create divergent conventions.

### Layer-specific acceptance

- Root and bootstrap: main.go is a thin public facade, exposes Bootstrap and justified typed capabilities. Constructors and registration composition belong in bootstrap/impl/client.go and routes.go. No direct SQL, policy or vendor code in root. A single NewClient(handler) may expose a composite of resource clients where appropriate; transactional producers, in-process event stores, offline commands and lifecycle APIs are distinct capabilities, not fake HTTP clients.
- Public contracts: client/ contains real client interfaces with supported @Client and @RequestLine for HTTP methods. No middleware, database credential structs or concrete SDK internals. Shared library facade exposes typed aliases/functions from private implementation; never import another module's internal packages.
- DTOs and entities: controller/service signatures consume/return owner-defined request/response DTOs; DTOs belong in dto/, not service implementation files. Repository works with persisted entities and internal projections. Map entity to response explicitly, avoid aliases such as search.Result[entity.Activity] at public boundary. Introduce typed entities for real persisted records when useful; query projections may remain narrow typed structs, not fake entities. Preserve PATCH omission/null/value, sensitive-field exclusion and stable JSON semantics.
- Repository: @Repository on supported contracts, @Entity on mapped records; all authored SQL and reusable GORM predicates, table/column/order/locking expressions live in repository/<resource>/constants/query/ or named constants. Keep SQL parameterized, use typed clause constructs, preserve optimistic versions, locks, unique constraints, tenant scope and transactional outbox. Resource helpers own query assembly/error mapping; no HTTP or domain workflows. Each owner exposes relevant storage/readiness checks; aggregate readiness composes them with existing mandatory dependencies, never skips migrations or required indexes.
- Controller: interface/impl under real access tier, typed decoding and shared pipeline/ValidationRules, constants for body limits, timeouts, errors and capabilities; helpers only when reused. Route registration via one service-owned RegisterHTTP entry composing generated route groups. Preserve exact access classification, provider callback boundaries, signed workload/actor checks, CSRF, rate limits, deadlines and response envelopes. A structural move is not a route-policy migration.
- Validator: contract plus implementation when there is a genuine boundary; Foundation PersonValidator is reference. Pure normalization/validation, error mapping and resource rules; no remote I/O or DB. Keep authorization separate.
- Services: resource interface, impl composition, operation-owned behavior. Use typed flows and @ChainOfResponsibility for meaningful multi-step operations; use @Strategy for genuine replaceable behavior. Use the shared pipeline for prepare/load/authorize/validate/persist/emit when appropriate. Do not force a chain on simple read/pure helpers. Keep transaction and event boundaries explicit. Prefer smaller named predicates to long compound conditions; never replace a security-critical ordered decision with an unordered map iteration.
- Events: use Foundation's producer structure as baseline: typed contract, impl, operations, flows/helpers/strategies when warranted. Producers own domain meaning and validation. Consumers verify provenance, schema, scope, idempotency and deliver to owning use case; never own upstream domain rules. Maintain event IDs, version, correlation, causation, envelope and transaction semantics. Do not duplicate events or weaken replay rules.
- Constants and utils: centralize repeated semantic literals in the narrowest owner; Core owns generic HTTP/header/media/error codes and reusable pure functions; Platform library owns shared scope/session/authorization contracts. Service domain codes remain with the service and may be exposed through a public contract. Prefer typed enums/maps for stable registries; preserve explicit ordered/security logic. Reuse Go stdlib where clearer. Consider typed IsEmpty/IsNotEmpty, IsBlank, IsValidUUID/IsInvalidUUID, IsEqual/IsNotEqual, HasError and TrimSpace only for real repeated semantics; do not wrap error as generic emptiness, use reflection-based nil checks indiscriminately or remove nil/error checks.
- Annotations: apply implemented @Entity, @Repository, @Service, @Strategy, @ChainOfResponsibility, @Routes/verbs, @Client/@RequestLine, @Mapper, @PatchRequestDto, @Searchable, @Event, @ExternalService/@Provider, @Validator, @Transactional where supported by active processors. Annotation comments do not implement security, DI, transactions, runtime behavior or event delivery. Audit processor support before applying; do not use @Proxy for an HTTP-exposed operation.
- Formatting: inspect every maintained Go file for gofmt/import grouping, spacing, readable control flow, meaningful names, no unused imports and no compressed one-line multi-step logic. Prefer explicit Go error checks. Do not alter business logic to make code aesthetically uniform.
- Resources: docs, README, test sources, OpenAPI and migrations remain in owner internal/resources. No new test suites in this phase; relocate existing ones when necessary and record required regeneration. Owner docs describe current architecture, not stale transitional plans.

## 4. Service-specific audit and refactor batches

### R1 — Shared technical foundations
- Inspect backend/libs/core/utils, http, errors, pipeline, request, search, gateway, events and annotations before adding utilities or new constants. Deduplicate only identical stable semantics.
- Inspect backend/libs/platform/scope and session; choose one shared authorization facade for request/verifier, route policy and generic authenticated handler. Use internal/src/{contracts,constants,helpers,operations} as appropriate; keep Registry database credential lookup and Registry-specific remote route policy in Registry.
- Migrate consumers together, including launcher and service bootstraps. No dependency from libraries into service implementations.

### R2 — Foundation (reference)
- Inspect main, client/person, bootstrap, person controller, DTOs, entities, person/contact repositories, validators, mappers and event producer.
- Extract contact/person Where, Order, Select, conflict columns and stale-contact deletion expressions to resource constants; preserve parent locking and atomic child replacement.
- Retain Person create chain Prepare → Idempotency → Contacts → Persist. Review get, update, deactivate, search operations and producer/mapper/search contracts; simplify redundant wrappers without changing behavior.
- Align all validators with typed ValidationRules. Review scoped route/client wiring. Treat Foundation as a reference only after closing its own findings.

### R3 — Registry
- Inspect client/authorization/{authorization,handler,policy,remote}.go: move generic contracts, policy and authenticated handler to Platform authorization; retain concrete Registry verifier, key lookup result and Registry-specific outbound operation policy with Registry. Expose actual project/tenant/workload clients only.
- Refactor project, tenant, workload, key, grant and authorization repositories; consolidate constants/query and readiness checks.
- Separate live authorization request validation, key/grant lookup, signature verification, claims validation and scope binding into meaningful operations; preserve exact URI/method/audience/target, credential time fences and fail-closed rules.
- Refactor project/tenant/workload lifecycle controllers, validators, typed clients, bootstrap and route registration. Preserve existing authorization semantics; new lifecycle features belong in architecture plan.

### R4 — Infrastructure
- Inspect messaging client, DTOs, entity, mapper, validator, repository, worker/bootstrap, NATS external adapter and publish/consume/replay/health operations.
- Extract messaging claim, identity, lease, retry, finish, replay, retention SQL and status/column constants; preserve full scoped event key, transaction participation, SKIP LOCKED and stale-worker fencing.
- Separate publish/consume/replay/scheduling behavior into typed operations; preserve acknowledgment, retries, bounded concurrency, cancellation/join and health. Do not add HTTP or domain-specific entities to match other services.

### R5 — Audit
- main.go: consolidate receipt/project activity HTTP client constructors into a typed aggregate facade; keep producer/replay/operator capabilities distinct if their dependencies differ. Move wiring into bootstrap. Standardize projectactivity naming in client, impl, controller, validator, repo and service.
- repository/activity: extract tenant/self predicates, conflict receipt SQL, table/columns and search config. repository/rejection: introduce RejectedEvent entity; use typed record and query constants. Review EventReceipt and MutationReceipt entities and project activity projections.
- repository/schema: redistribute relevant schema/readiness checks to owning repositories and compose them; preserve all required checks.
- dto/activity/response.go: replace entity-backed response alias with typed Activity DTO/page, mapper and safe fields. Do not define DTOs inside services.
- controller/projectactivity/restricted and receipt/restricted: move timeout/body/error/capability constants and common pipeline helpers out of inline handlers. Consolidate RegisterHTTP route composition without widening access.
- validators/activity, projectactivity and events: typed interfaces, pure helpers, consistent filenames and event-specific operation implementations. Remove redundant local UUID wrapper where Core utility suffices.
- services/activity, projectactivity, producer, receipt, replay, storage and monitoring: extract meaningful search/ingest/replay/retention/health operations; keep impl wiring minimal and retain visibility, cursor, conflict and replay invariants.
- events/consumers/activity: align with Foundation's event structure. Identity/Person/Connection business-event interpretation belongs in the owning producer, not Audit. Introduce a generic authorized ingestion contract/adapter only if needed to preserve existing semantic receipts. Do not simply delete RegisteredOccurrence/source validation and leave a trust hole. If changing event protocol/producer compatibility is required, defer the coordinated cutover to A5 and record the dependency. Keep generic envelope, provenance, ownership, payload and deduplication checks.
- Consolidate Audit capability constants (project activity read/write, receipt read/write where actual operations exist), error definitions and operation constants. Do not invent unsupported permissions.

### R6 — Integration
- Inspect client connection/mail/mailreconciliation/principal; root and bootstrap; provider registry and externalService/mail/{gmail,outlook}; connection/mail/provider services; webhook/controller and watch/connection/maildelivery/ownership repositories.
- Normalize typed provider contracts and @Provider/@ExternalService declarations. Separate vendor OAuth, refresh, send, action, catalog, push and watch implementations; preserve vendor-specific protocol behavior.
- MIME: inspect BuildMIME and helper files; extract header/media/charset/base64/line length constants, typed prepare/header/body/attachment/serialize steps when warranted. Keep generic MIME reusable within mail capability; preserve RFC formatting, attachment validation, encoding, header injection defense and Bcc confidentiality. Do not silently ignore decode/parse errors.
- Refactor connection create/get/list/disconnect/test/action/OAuth and system mail, watch renewal, delivery/reconciliation and webhook pipelines. Separate persistence from external calls and guard uncertain delivery against duplicate sends.
- Standardize DTOs, typed validators, event producer, query constants, response/error mapping, route registration and readable formatting.

### R7 — Identity
- Inventory account, accountrole, approval, approvalpolicy, authority, authorization, capability, credential, invitation, ownership, passwordtoken, projectcatalog, rbacprovision, registry, role and session repositories. Move existing query constants into constants/query and extract remaining inline expressions. Review real persisted entities and projections.
- Inspect account create/get/search/update/setup/lifecycle; authentication login/logout/refresh/reauthenticate/change-password/recovery; registration/invitation delivery; session resolution/revocation/reconciliation; role lifecycle; account-role preview/replace; capability discovery; project catalog and RBAC provisioning.
- Move approval create, approve, reject, cancel, read/search and execute logic out of impl into operations; explicit immutable-intent/reviewer/target/version checks and guarded transaction/audit receipt. Preserve atomicity and current eligibility/state-machine logic.
- Preserve Phase 1 centralized permission registration, delegation set and account-role validation. Consolidate remaining assignment normalization with boundary-specific UUID strictness, role limits and canonical ordering. Do not repeatedly rewrite stable helpers merely to create commits.
- Standardize security/principal/access policy and transport helpers, typed validators, DTO/mappers, errors/capabilities/personas, event producers and bootstrap/route registration. Remove school-named generic aliases, not actual project ownership.
- No new RBAC features or new auth flows here; unresolved semantic work goes to A1–A4.

## 5. Audit ledger and definition of done

Initial status: all batches R0–R9 pending; selected source inspections establish examples only. Do not interpret this document as completed source inventory.

For every finding maintain: ID | stage/service | file and symbol | guideline | severity | change | dependencies | status | commit | review evidence. For every resource maintain reviewed/total maintained files, changed paths and unreviewed paths. Update this plan or a linked owner-local audit ledger after each batch; record exceptions with rationale and approval. Do not claim "100%" from directory counts.

A batch is structurally complete only when all maintained files in its scope are read and classified, known issues resolved or approved, all affected consumers accounted for, and the invariants above reviewed. Final R9 gate additionally requires:
- all six services audited, resource layouts consistent, no unjustified public implementation packages;
- no known inline repository queries or duplicated semantic literals outside documented owner-specific exceptions;
- no unsupported annotations or empty pattern scaffolding;
- no known stale imports/route registrars or legacy compatibility code without approved necessity;
- every file formatting reviewed; automated gofmt status separately reported;
- docs and existing test locations aligned, required generator/build/test work recorded.

Architecture implementation is gated on this review. Generation/compilation/tests/coverage/CI remain NOT RUN until the separate verification phase. Commit each coherent batch to phase2-refactor; do not merge to develop or publish/deploy automatically.
