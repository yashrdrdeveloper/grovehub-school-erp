# R0 — Refactoring audit ledger

Branch: phase2-refactor. Baseline: 00c797e93f3593afd61f09c74c1d785205f17fb3.
References: [Refactor audit plan](REFACTOR_AUDIT_PLAN.md), [Architecture plan](ARCHITECTURE_PLAN.md), [file inventory](REFACTOR_AUDIT_INVENTORY.md).

## Progress

R0 is IN PROGRESS; R1–R9 remain pending. All six Platform service trees are enumerated: 1,174 tracked files (889 maintained Go source files, 191 test/resource files, 32 Markdown files, 56 SQL files and 6 other files). Five initial shared capability trees are enumerated (102 files). At this checkpoint, 76/102 of these files have been read, including all 39 maintained Go files, five READMEs and 32 existing test files. The outstanding 26 files in this group are Core HTTP test sources. Reading tests is contract review only, not test implementation or execution. Full consumer and remaining capability/service review is pending. The outer Core root test tree has not yet been inventoried in this ledger.

| Component | Inventory | Content review | Refactor |
| --- | --- | --- | --- |
| Core Utils | 18 files | 18/18 read | Pending |
| Core HTTP | 41 files | 15/41 read; all production source and README | Pending |
| Core Errors | 21 files | 21/21 read | Pending |
| Platform Scope | 5 files | 5/5 read | Pending |
| Platform Session | 17 files | 17/17 read | Pending |
| Other Core/Platform libraries | Top-level listing only | Pending | Pending |
| Platform services (6) | Full path inventory | Prior selected examples; full review pending | Pending |
| Platform launcher/cmd and project consumers | Top-level listing only | Pending | Pending |

## Initial source findings

All findings are OPEN; exact consumer impact and final changes require the owner review. Paths below are repository-relative. Severity follows the refactoring plan. No issue is treated as a confirmed runtime vulnerability from style alone.

| ID | Severity | File / symbol | Guideline gap and proposed action | Completion evidence |
| --- | --- | --- | --- | --- |
| R0-UTIL-001 | P1 | backend/libs/core/utils/utils.go; internal/src/operations/normalize/search.go — ValidateUUID | Canonical UUID validation exists; add typed IsValidUUID/IsInvalidUUID only if repeated callsites justify them, reusing existing strict validation rather than a second parser. Preserve distinction from NormalizeUUIDv7. | Public API and consumer review; same canonical lowercase/nonzero semantics. |
| R0-UTIL-002 | P1 | backend/libs/core/utils/internal/src/operations/strings/strings.go; utils.go | Existing nullable string conversions are not general predicates. Review actual repeated blank/equality checks before adding small typed helpers; no reflection or generic error-as-empty abstraction. | Document helper semantics and actual consumers, preserve existing nil/empty behavior. |
| R0-UTIL-003 | P2 | backend/libs/core/utils/internal/resources/docs/README.md | Tree incorrectly depicts README at root and omits normalize/search.go; public API description omits validation and strict timestamp/text operations. Correct documentation after refactor. | README matches tracked source and exported contracts. |
| R0-HTTP-001 | P1 | backend/libs/core/http/http.go; internal/src/constants/request.go | Existing facade exposes idempotency, trace and request/correlation headers. Inspect remaining constants, headercontext and transport before consolidating additional headers and media types. Avoid duplicate header owners. | Inventory and reuse one canonical owner for each shared header/media value. |
| R0-ERR-001 | P1 | backend/libs/core/errors/errors.go; internal/src/contracts/code.go | Typed Code exists, but facade has no shared standard error-code constants. Compare actual transport error mappings and service codes before extracting identical stable identifiers. | Generic codes centralized without changing service-specific contracts/status/retry semantics. |
| R0-AUD-001 | P1 | backend/projects/platform/services/audit/internal/app/dto/activity/response.go — Page | Prior source review confirms entity-backed response alias. Introduce explicit response DTO and mapping after examining exposed fields and consumers. | No persistence entity leakage; same intended public response contract. |
| R0-AUD-002 | P1 | backend/projects/platform/services/audit/main.go — NewReceiptClient, NewProjectActivityClient | Prior source review confirms multiple HTTP client constructors; design a typed aggregate facade while retaining distinct event producer/replay capabilities. | All actual callers migrated; no duplicate constructor compatibility alias. |
| R0-REG-001 | P1 | backend/projects/platform/services/registry/client/authorization/{authorization,handler,policy,remote}.go | Prior source review confirms mixed shared verification contracts, middleware and Registry-specific client behavior. Identify shared Platform contract/transport vs Registry-owned persistence and operation policy. | Dependency direction and exact method/URI/target verification preserved; consumers updated. |
| R0-INF-001 | P1 | backend/projects/platform/services/infrastructure/internal/app/repository/messaging/impl/{messaging,replay}.go | Prior source excerpts show inline GORM predicates and status/column expressions. Extract into resource-owned query/column constants after full review. | Full scoped event key, transaction participation, lease fencing and replay checks unchanged. |
| R0-ID-001 | P1 | backend/projects/platform/services/identity/internal/app/routes/http.go — RegisterHTTP, RegisterSessionResolution | Prior source review confirms split route registration. Consolidate only after actual bootstrap/launcher and route policy inventory. | One consistent service-owned entry; no access widening or lost route. |
| R0-INT-001 | P1 | backend/projects/platform/services/integration/internal/app/routes/http.go — RegisterHTTP, RegisterMailReconciliationHTTP | Prior source review confirms separate diagnostic registration. Review composition and preserve conditional availability. | Consistent entry point with diagnostics remaining properly protected and configured. |

| R0-HTTP-002 | P1 | backend/libs/core/http/internal/src/operations/endpoint/endpoint.go — call, responseBuffer, encodeQuery, expandPath | Single file combines request encoding, dispatch, bounded response buffering, envelope decoding, and reflection-based path/query conversion. Separate private responsibilities within endpoint; extract stable transport limits/headers. Preserve exact escaping, validation, response caps and status/error semantics. | Source and caller review demonstrate unchanged contracts and security checks; test execution deferred. |
| R0-HTTP-003 | P1 | backend/libs/core/http/internal/src/operations/request/json.go — DecodeJSON, DecodeStrictJSON; operations/response/writer.go | Duplicate JSON single-value check and repeated JSON media types; use one private decoder with explicit strict mode and owner-defined media constants. Preserve strict unknown-field rejection only for strict entry point. | Both public entry points retain their contract, content type remains identical. |
| R0-HTTP-004 | P2 | backend/libs/core/http/internal/src/operations/readiness/readiness.go; operations/request/json.go; operations/endpoint/{endpoint,struct}.go | Inconsistent import grouping, blank lines and compressed statements; move readiness timing/path constants to owner and format. Review default transport assumption separately; preserve fixed-origin/no-redirect/no-proxy behavior. | Readable layout, gofmt evidence, unchanged readiness limits and failure semantics. |
| R0-HTTP-005 | P1 | backend/libs/core/http/internal/src/operations/tracing/{client,handler}.go; operations/response/writer.go | Repeated telemetry attribute and event names span tracing and response writing. Check telemetry capability ownership before consolidating; do not change emitted names or span boundaries. | Shared constants only for genuinely identical telemetry semantics. |
| R0-ERR-002 | P2 | backend/libs/core/errors/internal/resources/docs/README.md; internal/resources/tests/unit-test/{contracts,operations}/ | README explicitly assigns domain codes/messages to consumers; preserve that rule while documenting any truly generic transport codes adopted later. Several existing tests have standard/third-party import grouping issues. | Update owner documentation and format affected existing files without changing assertions. |
| R0-SCOPE-001 | P2 | backend/libs/platform/scope/internal/src/contracts/scope.go; internal/resources/docs/README.md | Inconsistent declaration alignment and stale cutover language; current scope shape and exact grant matching remain deliberate. Do not replace scope IDs with UUID-only validation without consumer review: tests intentionally use opaque identifiers. | Formatting and current-state docs; matching and delegation semantics preserved. |
| R0-SESSION-001 | P0 review | backend/libs/platform/session/internal/src/operations/tenant/tenant.go — TenantGeneration, CheckTenantSession | Missing tenant policy returns generation zero without an error; existing isolated tests explicitly depend on this fallback. Tenant-scoped execution without an authoritative lookup may reach it. Map production, operator and isolated callers before removing fallback; require explicit authoritative dependency for production tenant access. This is a confirmed conditional behavior, not evidence of an exposed exploit. | Exact caller and bootstrap inventory, explicit fail-closed production policy and no accidental offline bootstrap breakage; regression proof deferred. |
| R0-SESSION-002 | P1 | backend/libs/platform/session/internal/src/operations/tenant/scoped.go — LookupScopedTenant; internal/src/operations/tenant/tenant.go — ResolveTenantState | Scoped lookup checks target shape and generation but relies on lookup contract to bind returned project; tenant-only resolver checks returned ProjectID. Reconcile authoritative state contracts with Registry and verify all adapters; do not silently broaden acceptance of mismatched state. | One documented ownership contract and explicit project/tenant verification at actual trust boundaries. |
| R0-SESSION-003 | P1 | backend/libs/platform/session/internal/src/contracts/tenant.go; operations/principal/principal.go; session.go | School-specific comment in generic contract; principal context functions assume nonnil context and basic account/session IDs; do not treat structural presence as authentication. Review use of Admin and fixed-project adapter before removing legacy fields/functions. | Generic terminology, explicit trust contract and caller-reviewed changes; no policy weakening. |

The previous user-provided Audit/Foundation/Integration review remains incorporated in the refactoring plan; those examples require exact source verification in each service batch rather than marking them fixed or fully audited now.

## Next batch

1. Read the remaining 26 Core HTTP test sources and inventory the outer Core test tree; finish existing contract review without executing tests.
2. Inventory and inspect headercontext, gateway, telemetry and other affected shared capabilities. Record real consumer paths for UUID validation, common errors, headers and Registry authorization.
3. Map production session generation/lookup callers and Registry/launcher wiring before modifying security-sensitive fallback. Review project consumers and provider route bindings.
4. Continue the six-service content review resource by resource. R0 remains open; no implementation batch or architecture functionality is marked complete.

## Verification

No production file changed. No annotation generation, gofmt execution, builds, tests, coverage, CI or deployment verification. No merge or release performed.
