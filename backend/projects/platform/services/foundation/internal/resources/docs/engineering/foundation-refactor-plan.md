# Foundation refactoring plan — Audit-aligned architecture

**Working branch:** `foundation-refactor` (created from `develop` at `e708c1722e21732500717d6fc5f160d5c4a4ec7e`).
**Reference:** Audit architecture and independent CI at the same commit.
**Status:** Architecture implementation in progress; independent formatting, generation and compilation passed through Batch 10 (`c11393a4`). Batch 11 consolidates mutation validation at the shared controller boundary and search query preparation at the service boundary. Full platform verification, integration tests and measured coverage are pending.

## Scope and findings

Inventory at the baseline: 142 maintained files (1 main, 3 public client files, 90 internal app files, 10 non-test resource files, 38 test/support files). Every baseline path is listed below. Production source and resource content reviewed; existing test files were inspected for suite/test declarations, focus and relevant imports rather than running suites or verifying every assertion. OpenAPI was inspected at route/schema inventory level. This is not a build, runtime, or security certification. The merged platform executable has known Identity permission.SchoolDelegable compile failures; do not change Identity during Foundation refactoring.

Foundation is a global Person–Contact identity aggregate, not a tenant profile store. Infrastructure owns asynchronous messaging. Keep Foundation generic, preserve UUIDv7, contact uniqueness, version guards, contact verification, PATCH tri-state, transactional events, idempotency, search cursor and generated client contracts. Do not retain redundant legacy adapters: migrate actual callers atomically. No new business feature or schema ownership change without explicit review.

### Critical findings

- P0: initial schema Up drops the Foundation schema with CASCADE and deletes a migration table. Replace destructive deployment behavior; reset must be a separately authorized disposable-development operation. Review migration Down too.
- P0/P1: code is in controller/person/protected although routes are restricted; the external wrapper requires verified platform workload execution and exact grants, private client uses a separate trusted mux. Preserve and review both boundaries; do not assume an internal HTTP handler alone authenticates callers.
- P1: bootstrap mixes builder/runtime and route composition; direct nil checks, string errors and service identifiers. Add typed checks and explicit schema readiness without running migrations in runtime.
- P1: producer optional variadic Audit dependency can silently omit tenant Audit when misconfigured. Make required vs deliberately absent Audit behavior explicit; verify trusted tenant context and same transaction; global records must not acquire fabricated tenancy. Current Person Changed event carries contact PII; retain existing authorized contract and prohibit logging.
- P1: search field names duplicated in config, validation and cursor; supported @Searchable is already in use unlike scoped Audit. Generator requires literal keys/shape: prove constant support before replacing checked literals; otherwise retain required literals and verify registry consistency.
- P1: create builds a local entity through an ignored background-context pipeline decision; simplify without weakening atomic persistence. Review direct-service validation (Create assumes controller validation, Update revalidates, Search normalizes again). Choose canonical rules, avoid duplicate normalization, preserve error precedence or explicitly document changes.
- P1: duplicate contact identity and PostgreSQL error classifier, raw SQL expressions, monolithic repository implementations. Preserve parameterization, locks, rollback and version predicates.
- P2: stale product docs show /protected URLs and outdated IAM statement; align with verified generated restricted API.
- P2: comment-only queryparams.go, formatting, repeated metadata mapping, unsupported mapper shapes. Avoid pointless abstractions.

## Implementation sequence (architecture before tests)

| Phase | Work | Completion gate |
|---|---|---|
| 0 | Verify branch, inventory, dependency graph and external callers (launcher, Identity, registry, school/project wrappers, generated client), inspect baseline CI. | Record exact caller migrations, no changes outside required scope. |
| 1 | Repair migration safety and bootstrap composition, required dependencies, schema checks, constants and runtime boundary. | Typed composition; no runtime DDL; no destructive Up; migration SQL reviewed. |
| 2 | Restricted HTTP package and generated route/client contracts; shared controller helpers, capability/header constants and validation config. | Exact paths preserved; authorization before decoding on external mux; private mux not publicly registered; compile generated route/client. |
| 3 | DTOs, entities, mapper generation and shared domain constants. | All JSON/GORM/validation contracts preserved; supported directives pass generator. |
| 4 | Person/Contact repositories: narrow interfaces, operation files, query config, SQL constants, classifier, transaction preservation. | @Searchable still generates; parameterized predicates/locks/version checks unchanged. |
| 5 | Validators and canonical search/identity registry; shared contact identity; limits. | UUIDv7 and PATCH semantics unchanged; supported annotations, no raw duplicated rules except generator-required literals. |
| 6 | Services: create, get, update, search, deactivate; helpers, dependency guards and canonical validation. | Idempotent retries/no-op semantics; same atomic UoW; no duplicate event; batched contacts. |
| 7 | Event producer, typed pipeline and Audit integration; source/scope/metadata and publication ownership. | Trusted scope, correct operation/type, global/tenant distinction, transaction and PII protection retained. |
| 8 | Delete unused files/adapters; update docs/OpenAPI; format; generate overlay and independently compile Foundation. | Foundation-specific formatting and build pass; no new Identity changes. Existing tests only migrated for necessary references. |
| 9 | After architecture approval, repair/expand tests with Ginkgo/Gomega and @Mock/@Testing; add per-file coverage, SQL integration and negative auth cases. | 100% measured coverage goal; independent integration/transaction verification. |

## Proposed target layout

```text
services/foundation/
├── main.go
├── client/person/
└── internal/
    ├── app/
    │   ├── bootstrap/{bootstrap.go,dependencies.go,constants/,contracts/,helpers/,impl/}
    │   ├── constants/{data/fields/,data/contact/,data/person/,capability/,error/,events/}
    │   ├── controller/{constants/,contracts/,helpers/,person/restricted/}
    │   ├── dto/person/
    │   ├── entity/
    │   ├── events/producers/person/{person.go,impl/,operations/changed/}
    │   ├── helpers/                 # only genuinely shared pure Person/contact helpers
    │   ├── mappers/person/{person.go,helpers/,impl/}
    │   ├── repository/{helpers/,person/{config/,constants/,helpers/,impl/},contact/{constants/,helpers/,impl/}}
    │   ├── routes/http.go
    │   ├── services/person/{person.go,helpers/,impl/,operations/}
    │   └── validators/person/{person.go,constants/,helpers/,impl/}
    └── resources/{api/,docs/,migrations/,tests/}
```

New files/folders are conditional on a concrete responsibility, not placeholders. A single route group, a simple read and an already supported generated search do not require artificial maps/chains or handwritten substitutes. Maintain annotations at supported targets only. Go struct tags and generator-required field lists remain literals. Shared Core changes require independent justification and caller checks; do not move Foundation-specific rules into Core.

## Verification procedure

Add Foundation scope to the existing formatter if needed and a read-only independent Foundation CI based on the Audit workflow (format tracked source, generate overlay, go build -overlay=.generated/overlay.json ./services/foundation/... from backend/projects/platform). Check generated route, client, mapper, search, event and entity code; do not commit generated artifacts. Review migrations against disposable PostgreSQL in the later integration phase; no schema reset in CI except an explicitly disposable DB. Full platform failure from Identity must be reported separately. Do not claim tests or coverage passed until executed. A source-wide dependency scan and external call-site verification are gates, not completed findings in this plan.

## File-by-file implementation register

Paths are relative to services/foundation. KEEP means preserve architecture, not necessarily zero formatting changes. REVIEW means verify actual generator/runtime behavior before change. DEFER means no new tests or coverage work in the architecture phase; necessary import/contract updates are allowed. The inventory was matched against the exact Git tree at the base commit.

### Public entrypoints and client contracts

| File | Action | Required work |
|---|---|---|
| `main.go` | KEEP | Typed bootstrap facade; remove trailing whitespace only; verify external consumers before renaming aliases. |
| `client/auditpolicy/policy.go` | REMOVE | Internal owner is `internal/app/events/auditpolicy/`; bootstrap constructs the policy directly. No public validation callback or policy facade. |
| `client/person/constants/error.go` | KEEP | Public aliases are intentional client contract; align formatting and expose only externally required stable definitions. |
| `client/person/person.go` | KEEP | Retain @Client/@RequestLine and internal DTO aliases; preserve five restricted routes and created boolean; regenerate and verify bindings. |

### Bootstrap and routes

| File | Action | Required work |
|---|---|---|
| `internal/app/bootstrap/bootstrap.go` | REFACTOR | Retain Bootstrap and Runtime interfaces; correct owned-worker comment because Infrastructure delivers events. Decide readiness contract from actual module consumers. |
| `internal/app/bootstrap/dependencies.go` | KEEP | Typed dependencies already present; standard import grouping and explicit required contracts. |
| `internal/app/bootstrap/impl/bootstrap.go` | SPLIT | Separate builder/build.go and runtime.go; typed nil/GORM handle checks, canonical bootstrap errors/log constants, compose explicitly, schema readiness checks without migrations at startup. |
| `internal/app/bootstrap/impl/client.go` | REFACTOR | Separate internal mux construction from builder; preserve private mux trust boundary and generated routes; ensure no exported unauthenticated listener. |
| `internal/app/bootstrap/impl/entrypoint.go` | REFACTOR | Use shared database checks and bootstrap error definitions; preserve migration target; wrap underlying errors without duplicating strings. |
| `internal/app/bootstrap/impl/events.go` | REFACTOR | Explicit event producer and Audit dependency construction; central domain policy; keep transactional outbox owned by Infrastructure. |
| `internal/app/bootstrap/impl/operator.go` | REFACTOR | Use service-name constant; retain business database migration registration, no unnecessary operator command scaffolding. |
| `internal/app/bootstrap/impl/routes.go` | SPLIT | Move repo constructors to repository.go and service composition to services.go; routes.go only controller construction/registration; share mapper and validator instances. |
| `internal/app/client/person/impl/person.go` | KEEP | Generated HTTP implementation; add interface assertion, typed dependency guard at construction; preserve handler field required by generator. |
| `internal/app/constants/error/person.go` | REFACTOR | Keep HTTP codes/messages and definitions; centralize sentinels only where identity comparisons matter; add canonical dependency/unavailable definitions as needed. |
| `internal/app/constants/events/operation.go` | REFACTOR | Single domain-owned Operation enum and validation; eliminate duplicate lifecycle strings in Audit policy, keep generated event type/topic distinct. |
| `internal/app/routes/http.go` | REFACTOR | Use actual restricted controller package and generated registration name; typed controller composition with nil protection; one route group needs no artificial map. |

### Controller, DTOs, entities and mapper

| File | Action | Required work |
|---|---|---|
| `internal/app/controller/person/protected/person.go` | MOVE | Move contract to controller/person/restricted/person.go; verify generator group resolution and exact /foundation/restricted/persons paths; no compatibility aliases. |
| `internal/app/controller/person/protected/impl/person.go` | MOVE+REFACTOR | Move to restricted/impl; separate handlers by operation if meaningful, add interface assertion and shared request config. Evaluate strict JSON/query and bounded body before rollout; align validation with service; preserve 201/200, error codes and HTTP shape. |
| `internal/app/controller/person/protected/impl/restricted.go` | MOVE+REFACTOR | Move wrapper to restricted/impl or dedicated helpers; central capability/header constants and utils typed-nil checks; keep platform workload verification before binding; test both external/private muxes. Do not convert global persons into tenant-owned rows. |
| `internal/app/dto/person/operations.go` | REFACTOR | Use supported @Valid directives where equivalent to tags; preserve typed request wrappers and only actual transport sources. |
| `internal/app/dto/person/params.go` | REVIEW | Keep trim/UUIDv7 rules and path gid; use supported annotations only where generator equivalent, keep literal struct tags. |
| `internal/app/dto/person/queryparams.go` | DELETE | Comment-only placeholder, no query parameter contract. |
| `internal/app/dto/person/request.go` | REFACTOR | Preserve @PatchRequestDto and absent/null/value behavior; use supported DTO validation annotations, isolate contact/name DTOs only if meaningful, keep 100-rune limit and normalize tags. |
| `internal/app/dto/person/response.go` | KEEP | Keep public response contracts, non-nil contact arrays and string status; no persistence internals leaked. |
| `internal/app/entity/contact.go` | REFACTOR | Keep @Entity and GORM tags; move typed ContactType/values to canonical constants/data package if generator and consumers support; preserve composite key. |
| `internal/app/entity/person.go` | REFACTOR | Keep @Entity and UUIDv7 GID, nullable idempotency fields, version/timestamps; consolidate status constants, no schema change by cosmetic refactor. |
| `internal/app/mappers/person/person.go` | REFACTOR | Retain @Mapper; evaluate generated single-record contact response and supported scalar mappings; existing two-input aggregate response must stay explicit unless valid mapping input DTO supports every field. |
| `internal/app/mappers/person/impl/person.go` | REFACTOR | Extract contact grouping and scalar transformations to mapper helpers; use generated contact mapper when supported. Preserve email/phone empty arrays, unknown-type behavior, nullable middle name, error metadata mapping. |

### Persistence

| File | Action | Required work |
|---|---|---|
| `internal/app/repository/constants/errors/contact.go` | REFACTOR | Keep contact uniqueness/owner-mismatch sentinels; move to contact-owned boundary and migrate references consistently, not duplicate aliases. |
| `internal/app/repository/constants/errors/person.go` | REFACTOR | Keep not-found/version/idempotency sentinels; person-owned boundary as in Audit. |
| `internal/app/repository/constants/keys/contact.go` | REFACTOR | Retain exact unique constraint name; consolidate with contact query/constraint constants. |
| `internal/app/repository/constants/keys/person.go` | REFACTOR | Retain exact partial unique index name; consolidate person query/constraint constants. |
| `internal/app/repository/contact/contact.go` | KEEP | Retain narrow @Repository aggregate-child contract; add separate schema-check contract only if required for bootstrap. |
| `internal/app/repository/contact/helpers/errors/contact.go` | REFACTOR | Reuse PostgreSQL unique-violation classifier with canonical SQLSTATE 23505; preserve unrelated errors. |
| `internal/app/repository/contact/impl/contact.go` | SPLIT | Constructor plus read.go/owners.go/replace.go; extract shared parameterized type/value predicates, constants, owner lock, primary reset/upsert/stale deletion; preserve transactional atomicity and no-query empty behavior. |
| `internal/app/repository/person/helpers/errors/person.go` | REFACTOR | Share unique-violation classifier with contact; map only exact idempotency constraint. |
| `internal/app/repository/person/helpers/search/person.go` | MOVE+REFACTOR | Move config to repository/person/config/search.go plus query constants/relational helper. IMPORTANT generator checks literal field keys: keep required literal config keys or prove generator supports constants before changing; synchronize with canonical field registry via verification. |
| `internal/app/repository/person/impl/person.go` | SPLIT | Constructor and create/read/update/search files; named query/column constants; shared not-found mapping; preserve optimistic expected version and @Searchable delegate; no hand-written replacement. |
| `internal/app/repository/person/person.go` | KEEP | Keep @Repository interface and typed search query; separate startup schema checks if needed, avoid widening business contract. |

### Event publication

| File | Action | Required work |
|---|---|---|
| `internal/app/events/producers/person/person.go` | KEEP | ChangedProducer interface; preserve enqueue signature and ownership. |
| `internal/app/events/producers/person/impl/person.go` | REFACTOR | Inject typed pipeline interface and explicit Audit client instead of optional variadic first element; define deliberate skip for global/no-tenant events; rename schoolgateway alias to session; source/asset constants; check trusted scope and transaction, no accidental loss of required tenant Audit. |
| `internal/app/events/producers/person/operations/changed/changed.go` | KEEP | Retain @Event topic/type/source and old/new snapshot wire contract; no raw PII logging; do not rename generated identifiers without consumer review. |
| `internal/app/events/producers/person/operations/changed/flows/changed.go` | KEEP | Typed Change state; keep transport-independent. |
| `internal/app/events/producers/person/operations/changed/helpers/changed.go` | REFACTOR | Use typed-nil helpers; combine identical update/deactivate predicate; preserve no-op suppression and creation conditions. |
| `internal/app/events/producers/person/operations/changed/helpers/envelope.go` | REFACTOR | Use utils for snapshot nil checks, retain generated identifiers, UTC/context metadata and explicit absent-snapshot behavior; validate publication eligibility before enqueue. |
| `internal/app/events/producers/person/operations/changed/helpers/message.go` | REFACTOR | Canonical scope/header constants and utils; verify trusted scope, source binding and active transaction; preserve platform-global event scope and payload shape. |
| `internal/app/events/producers/person/operations/changed/helpers/metadata.go` | REFACTOR | Central event metadata key constants; generated topic/type/source remain owner; never include contact payload in metadata. |
| `internal/app/events/producers/person/operations/changed/pipeline.go` | REFACTOR | Expose narrow pipeline contract; keep coreevents.Run if supported and sufficient, not duplicate orchestration; dependency guards for strategy/store; annotation only if generator supports this shape. |
| `internal/app/events/producers/person/operations/changed/strategies/impl/changed.go` | KEEP | Retain @Strategy implementation, interface assertion and pure helper delegation; normalize formatting. |
| `internal/app/events/producers/person/operations/changed/strategies/strategy.go` | KEEP | Typed strategy contract; retain supported annotation target and avoid duplicate unsupported directives. |

### Service composition and shared helpers

| File | Action | Required work |
|---|---|---|
| `internal/app/services/person/person.go` | KEEP | Five use-case contract; maintain typed return values and created flag. |
| `internal/app/services/person/impl/person.go` | REFACTOR | Explicit mapper/validator/repository/UoW/producer injection; remove incidental panic by choosing fail-fast checked composition or typed error, not silent producer omission; migrate callers and fixtures; normalize constructor names. |
| `internal/app/services/person/helpers/contacts.go` | REFACTOR | Share typed contact identity with validator/update; preserve verification by normalized identity and defensive copy; review creation-time preservation for unchanged existing values; separate mapping from aggregate association. |
| `internal/app/services/person/helpers/errors.go` | REFACTOR | Ordered error translation rules and common definitions, preserve metadata/status and errors.Is behavior. |
| `internal/app/services/person/helpers/read.go` | REFACTOR | Keep aggregate read helper; inject validation contract or shared pure GID normalizer consistently; normalize canonical GID once, map both repo errors and contact errors without repeated metadata construction. |
| `internal/app/services/person/helpers/search_details.go` | REFACTOR | Core null checks and deterministic sorting; retain lower-case projection, GID/name/contact contents and defensive copying. |

### Create, Get and Deactivate operations

| File | Action | Required work |
|---|---|---|
| `internal/app/services/person/operations/create/create.go` | KEEP+REFACTOR | Retain @ChainOfResponsibility; add validation/authorization stage only if verified necessary for non-HTTP callers, preserve four business phases and short circuit. |
| `internal/app/services/person/operations/create/flows/create.go` | KEEP | Typed state; add normalized request only if validation boundary changes; never store transport dependencies. |
| `internal/app/services/person/operations/create/helpers/errors.go` | REFACTOR | Canonical create/read error outcomes; avoid duplicate factory in Creator. |
| `internal/app/services/person/operations/create/helpers/person.go` | REFACTOR | Move mapping-only work to mapper where supported; keep lifecycle defaults and version 1 named constant, UUIDv7 and explicit clock input. |
| `internal/app/services/person/operations/create/strategies/impl/contact.go` | REFACTOR | Use IsEmpty for zero length, retain numeric >1 conflict; simplify nested pipeline decisions, preserve existing-contact dedup and exact error mapping. |
| `internal/app/services/person/operations/create/strategies/impl/create.go` | REFACTOR | Constructor only plus strategy dependency wiring; extract existing-person response and error mapping helpers; inject validator if direct service calls supported. |
| `internal/app/services/person/operations/create/strategies/impl/idempotency.go` | REFACTOR | Use IsEmpty and explicit ordered lookup; same fingerprint and matching/mismatched key semantics, no event for replay. |
| `internal/app/services/person/operations/create/strategies/impl/persist.go` | REFACTOR | Remove ignored Decide(context.Background()) for local assignment; build once, map response once, retain transaction sequence and uniqueness recovery after rollback; preserve @Transactional semantics. |
| `internal/app/services/person/operations/create/strategies/impl/prepare.go` | REFACTOR | Read idempotency header once; use Core emptiness checks; preserve contactless create requiring key, normalize before fingerprint, validate before DB writes. |
| `internal/app/services/person/operations/create/strategies/strategy.go` | KEEP+REVIEW | Typed ordered steps and @Strategy; update only if real validation stage introduced. |
| `internal/app/services/person/operations/getbygid/getbygid.go` | KEEP | Single direct delegation; no artificial chain for one step. |
| `internal/app/services/person/operations/getbygid/strategies/impl/getbygid.go` | REFACTOR | Use shared aggregate read/validation; typed dependency checks; no extra reads. |
| `internal/app/services/person/operations/getbygid/strategies/strategy.go` | KEEP | One Execute contract; preserve simple read. |
| `internal/app/services/person/operations/deactivate/deactivate.go` | KEEP | Annotated load/prepare/persist chain, early return semantics. |
| `internal/app/services/person/operations/deactivate/flows/deactivate.go` | KEEP | Typed aggregate and changed state. |
| `internal/app/services/person/operations/deactivate/strategies/impl/deactivate.go` | SPLIT | Separate prepare/persist/conflict reconciliation if needed; align transaction helper with create/update, preserve no-op, version check and already-deactivated recovery. |
| `internal/app/services/person/operations/deactivate/strategies/strategy.go` | KEEP | Typed stages, no unrelated business logic. |

### Search and Update operations

| File | Action | Required work |
|---|---|---|
| `internal/app/services/person/operations/search/flows/search.go` | KEEP | Typed query/cursor/result; maintain current single-sort contract unless explicit feature change. |
| `internal/app/services/person/operations/search/helpers/cursor.go` | REFACTOR | Core IsEmpty and shared field extractors; validate last item, maintain opaque cursor/page ties and exact current format. |
| `internal/app/services/person/operations/search/helpers/fields.go` | REFACTOR | Canonical field constants and named extractors; preserve lower-case and RFC3339Nano sort semantics. |
| `internal/app/services/person/operations/search/search.go` | KEEP | Annotated Prepare/Query/Hydrate chain; avoid needless stages. |
| `internal/app/services/person/operations/search/strategies/impl/search.go` | SPLIT | Inject validator interface instead of helper import; split normalization/query/hydration as needed, keep one batch contact query and non-nil items, consistent error mapping. |
| `internal/app/services/person/operations/search/strategies/strategy.go` | KEEP | Typed search phases. |
| `internal/app/services/person/operations/update/flows/update.go` | KEEP+REVIEW | Keep normalized state for reconciliation and ContactsChanged; eliminate only redundant fields proven unused. |
| `internal/app/services/person/operations/update/helpers/contacts.go` | REFACTOR | Use shared typed contact identity; preserve comparison excluding timestamps and including verification/primary. |
| `internal/app/services/person/operations/update/helpers/patch.go` | SPLIT | Pure name patch and contact replacement helpers; isolate owner lookup from pure patch; use IsNull/IsNotNull while retaining Set distinction and explicit clear; do not add artificial strategy per field. |
| `internal/app/services/person/operations/update/strategies/impl/update.go` | SPLIT | Separate load/validate/apply/persist/reconcile responsibilities; validate before DB work where error semantics permit, avoid redundant normalization; preserve atomic Person/contact/events and version conflict/no-op recovery. |
| `internal/app/services/person/operations/update/strategies/strategy.go` | KEEP+REVIEW | Retain typed chain contract, extend only for real validation split. |
| `internal/app/services/person/operations/update/update.go` | KEEP+REVIEW | Keep @ChainOfResponsibility, ensure validation order explicit and no writes on failed validation. |

### Validation

| File | Action | Required work |
|---|---|---|
| `internal/app/validators/person/helpers/contacts.go` | REFACTOR | Move maxContactsPerType to constants; share typed identity; group normalization rules, retain duplicates/one primary/per-type max 10 and canonical email/phone. |
| `internal/app/validators/person/helpers/cursor.go` | REFACTOR | Use shared data field constants, preserve UUIDv7/time/text validators. |
| `internal/app/validators/person/helpers/errors.go` | REFACTOR | Canonical domain errors and field-path constants; preserve contact vs request mapping, explicitly map search errors. |
| `internal/app/validators/person/helpers/gid.go` | REFACTOR | Use Core UUIDv7 canonicalizer; return normalized value where callers require it rather than validate then query raw string. |
| `internal/app/validators/person/helpers/requests.go` | REFACTOR | Use typed nil checks without losing patch Set; normalize exactly once per canonical validation boundary; preserve request immutability. |
| `internal/app/validators/person/helpers/search.go` | REFACTOR | Move search limits and default sort to constants; inject through validator interface; evaluate explicit offset bound from Core; preserve single sort and cursor compatibility. |
| `internal/app/validators/person/helpers/search_fields.go` | REFACTOR | Share field constants with search cursor and repository; group field specs and normalizers; use Core IsEmpty after trimming; retain contact partial operators and status allowlist. |
| `internal/app/validators/person/impl/person.go` | REFACTOR | Add supported @Validator and interface assertion; expose normalization through interface and use named error mappers; expand only necessary rules for direct service calls. |
| `internal/app/validators/person/person.go` | REFACTOR | Expose NormalizeSearch and GID normalization if needed; typed create/update/search rules remain authoritative. |

### Resources, API and documentation

| File | Action | Required work |
|---|---|---|
| `internal/resources/api/openapi/v1/openapi.yaml` | REVIEW | Already declares restricted routes and workload bearer. Verify generated routing, error envelopes, idempotency header, PATCH and search fields; update only actual changes, regenerate clients. |
| `internal/resources/docs/README.md` | UPDATE | Link plan and completed architecture after implementation; document Foundation-only verification. |
| `internal/resources/docs/engineering/README.md` | UPDATE | Correct engineering links and implemented ownership; link plan distinctly from implemented docs. |
| `internal/resources/docs/engineering/architecture.md` | UPDATE | Correct protected path and tests location; record bootstrap composition, actual auth boundary, schema guards and generated mapping/search limits. |
| `internal/resources/docs/engineering/person_events_and_search.md` | UPDATE | Update config/helper paths and metadata/transaction contracts; document global vs tenant audit eligibility, PII and exact search fields. |
| `internal/resources/docs/product/README.md` | FIX | Stale protected/IAM statement contradicts current restricted workload boundary; fix after verifying router. |
| `internal/resources/docs/product/api_workflows.md` | FIX | Replace stale /foundation/protected/persons examples with restricted path and explicitly authorized workload prerequisites; preserve statuses and retry behavior. |
| `internal/resources/migrations/000001_create_foundation_schema.sql` | P0 FIX | Remove destructive DROP SCHEMA CASCADE and unrelated migration-state deletion from Up; use clean initial creation on disposable DB, preserve constraints/indexes; define explicit non-destructive rollback policy. No automatic production data reset. |
| `internal/resources/migrations/migrate.go` | REFACTOR | Use Core nil checks and named migration dialect/state/path constants; verify migration runner serializes Goose globals or uses scoped provider; preserve state table and embedded migration ordering. |
| `internal/resources/resources.go` | KEEP | Retain go:embed migrations/OpenAPI; ensure generated files not committed. |

### Existing test and support inventory (later phase; no new tests in architectural batch)

| File | Action | Required work |
|---|---|---|
| `internal/resources/tests/constants/person/person.go` | DEFER | Keep deterministic fixture IDs; extend only after contracts settle. |
| `internal/resources/tests/helpers/person/execution.go` | DEFER | Update synthetic execution context helpers for verified platform and tenant paths. |
| `internal/resources/tests/helpers/person/fixtures.go` | DEFER | Update fixtures for DTO/entity moves; preserve synthetic data and timestamps. |
| `internal/resources/tests/mocks/person/interfaces.go` | DEFER | Regenerate @Mock contracts after constructor/validator/route changes; migrate imports in architecture batch when needed. |
| `internal/resources/tests/unit-test/bootstrap/impl/bootstrap_test.go` | DEFER | Existing nil database/store cases; add typed nil, schema checks, composition and private mux later. |
| `internal/resources/tests/unit-test/client/person/impl/person_test.go` | DEFER | Existing GET/POST generated client; cover PATCH/search/deactivate and error/status mapping later. |
| `internal/resources/tests/unit-test/controller/person/protected/impl/person_test.go` | MOVE+DEFER | Move mirror to restricted; preserve five handlers and invalid DTO cases; add body/strict decode tests later. |
| `internal/resources/tests/unit-test/controller/person/protected/impl/restricted_test.go` | MOVE+DEFER | Move mirror; retain capability matrix; extend denied scope/typed nil/cache headers and private mux separation later. |
| `internal/resources/tests/unit-test/dto/person/suite_test.go` | DEFER | Review suite bootstrap vs supported @Testing; avoid duplicate runner. |
| `internal/resources/tests/unit-test/dto/person/validation_test.go` | DEFER | Preserve nested validation, Unicode lengths, PATCH null/omitted/value and immutability cases. |
| `internal/resources/tests/unit-test/events/producers/person/impl/person_test.go` | DEFER | Migrate explicit constructor; later cover tenant Audit publication, no-tenant skip and failures. |
| `internal/resources/tests/unit-test/events/producers/person/operations/changed/helpers/changed_test.go` | DEFER | Existing create/no-op/deactivate eligibility; cover typed nil and unknown operation. |
| `internal/resources/tests/unit-test/events/producers/person/operations/changed/helpers/envelope_test.go` | DEFER | Preserve event context IDs and snapshot identity fallback; cover invalid publication upstream. |
| `internal/resources/tests/unit-test/events/producers/person/operations/changed/helpers/message_test.go` | DEFER | Preserve typed envelope and missing scope rejection; add scope levels/source/transaction cases. |
| `internal/resources/tests/unit-test/events/producers/person/operations/changed/helpers/metadata_test.go` | DEFER | Preserve canonical keys and no PII. |
| `internal/resources/tests/unit-test/events/producers/person/operations/changed/pipeline_test.go` | DEFER | Update pipeline interface; cover rule wiring, enqueue failure and no-op. |
| `internal/resources/tests/unit-test/mappers/person/impl/person_test.go` | DEFER | Preserve GID, metadata, complete response, unknown contact type; cover generated mapping and empty arrays. |
| `internal/resources/tests/unit-test/repository/contact/helpers/errors/contact_test.go` | MOVE+DEFER | Follow error classifier ownership; preserve known and unrelated errors. |
| `internal/resources/tests/unit-test/repository/contact/impl/contact_test.go` | DEFER | Existing SQL mock reads and lock; add reset/upsert/delete ordering, rollback and uniqueness cases. |
| `internal/resources/tests/unit-test/repository/person/helpers/errors/person_test.go` | MOVE+DEFER | Follow classifier ownership; preserve exact SQLSTATE/constraint matching. |
| `internal/resources/tests/unit-test/repository/person/impl/person_test.go` | DEFER | Existing read/idempotency/version cases; add create/search and generated query assertions. |
| `internal/resources/tests/unit-test/routes/http_test.go` | DEFER | Preserve /foundation/restricted registration and 404; update generated route symbols. |
| `internal/resources/tests/unit-test/services/person/helpers/contacts_test.go` | DEFER | Preserve verified identity, copy and timestamps; add unchanged existing creation-time behavior. |
| `internal/resources/tests/unit-test/services/person/helpers/errors_test.go` | DEFER | Preserve all canonical error mappings and metadata. |
| `internal/resources/tests/unit-test/services/person/helpers/read_test.go` | DEFER | Preserve valid/invalid/not-found/read failures; add canonical normalized GID and typed nil. |
| `internal/resources/tests/unit-test/services/person/helpers/search_details_test.go` | DEFER | Preserve canonical projection and original contact order. |
| `internal/resources/tests/unit-test/services/person/impl/person_test.go` | DEFER | Update constructor precondition if panic replaced; verify all five operations wired. |
| `internal/resources/tests/unit-test/services/person/operations/create/create_test.go` | DEFER | Keep ordered steps, short circuit and missing terminal result; update new validation stage only if added. |
| `internal/resources/tests/unit-test/services/person/operations/create/helpers/person_test.go` | DEFER | Follow construction mapper/helper; preserve defaults and nullable name. |
| `internal/resources/tests/unit-test/services/person/operations/deactivate/deactivate_test.go` | DEFER | Keep load/prepare/persist order and early failure; add strategy-level retry/rollback later. |
| `internal/resources/tests/unit-test/services/person/operations/getbygid/getbygid_test.go` | DEFER | Keep delegation and failure behavior. |
| `internal/resources/tests/unit-test/services/person/operations/search/helpers/fields_test.go` | DEFER | Keep cursor extractors; add alignment with canonical allowlist and tie behavior. |
| `internal/resources/tests/unit-test/services/person/operations/search/search_test.go` | DEFER | Keep order and failure; add strategy-level batch hydration and cursor cases. |
| `internal/resources/tests/unit-test/services/person/operations/update/helpers/contacts_test.go` | DEFER | Keep identity/user-facing comparison; add ordering and verification cases. |
| `internal/resources/tests/unit-test/services/person/operations/update/update_test.go` | DEFER | Keep chain order/failure; add patch/reconciliation/atomicity strategy tests later. |
| `internal/resources/tests/unit-test/validators/person/helpers/contacts_test.go` | DEFER | Preserve normalization, max 10, uniqueness and primary flags. |
| `internal/resources/tests/unit-test/validators/person/helpers/gid_test.go` | DEFER | Preserve UUIDv7 and domain errors; add normalization consistency. |
| `internal/resources/tests/unit-test/validators/person/helpers/requests_test.go` | DEFER | Preserve request copies, patch states and minimal search; cover validation errors and boundary conditions. |

## Definition of done

- Every file in this register accounted for (retained, changed, moved or removed); no placeholder package or obsolete import.
- Annotation generation and independent Foundation compilation pass, tracked Go formatting clean.
- Restricted external workload checks and private mux boundary preserved; no project-specific logic in Foundation.
- Person/contact schema and transaction guarantees preserved; safe migration path and stable client/event/search contracts.
- All changed source documented under internal/resources/docs. Architecture approval precedes new test implementation and coverage work.
