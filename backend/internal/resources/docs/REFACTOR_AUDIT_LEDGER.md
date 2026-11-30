# R0 — Refactoring audit ledger

Branch: phase2-refactor. Baseline: 00c797e93f3593afd61f09c74c1d785205f17fb3.
References: [Refactor audit plan](REFACTOR_AUDIT_PLAN.md), [Architecture plan](ARCHITECTURE_PLAN.md), [file inventory](REFACTOR_AUDIT_INVENTORY.md).

## Progress

R0 is IN PROGRESS; R1–R9 remain pending. All six Platform service trees are enumerated: 1,174 tracked files (889 maintained Go source files, 191 test/resource files, 32 Markdown files, 56 SQL files and 6 other files). The five initial shared capability trees are also enumerated. Path classification is not content review. This batch reads 12 complete files (7 Core Utils Go files and its README, 2 Core HTTP files, 2 Core Errors files). The Core Utils production source review is complete at the pinned baseline, but its test/resource references and consumers still need review before edits. No implementation changes, generation, builds or tests performed.

| Component | Inventory | Content review | Refactor |
| --- | --- | --- | --- |
| Core Utils | 18 files | 8/18 read | Pending |
| Core HTTP | 41 files | 2/41 read | Pending |
| Core Errors | 21 files | 2/21 read | Pending |
| Platform Scope | 5 files | 0/5 read | Pending |
| Platform Session | 17 files | 0/17 read | Pending |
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

The previous user-provided Audit/Foundation/Integration review remains incorporated in the refactoring plan; those examples require exact source verification in each service batch rather than marking them fixed or fully audited now.

## Next batch

1. Read the remaining 10 Core Utils test files (without running tests), inspect actual UUID/blank/equality consumer patterns, and record their exact paths.
2. Finish Core HTTP, Core Errors, Platform Scope and Session full content review; inventory Core gateway/headercontext/other affected capabilities and launcher/cmd consumers. If a Git tree endpoint does not resolve, use the pinned contents listing and recurse by subdirectory; record inaccessible paths as blockers.
3. Continue the six-service file-by-file review, updating inventory READ status and findings per resource. R0 remains open until all maintained files in scope are accounted for. Do not start new architectural functionality.

## Verification

No production file changed. No annotation generation, gofmt execution, builds, tests, coverage, CI or deployment verification. No merge or release performed.
