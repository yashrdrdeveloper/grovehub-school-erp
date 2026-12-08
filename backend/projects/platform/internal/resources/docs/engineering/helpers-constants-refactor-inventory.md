# Platform Helpers and Constants Refactor Inventory

Closed 2026-12-08 on `refactor-next` at `555d82fd0` (`Refactor Helpers`). The worktree was clean before closure verification. This phase preserves the completed service-independence work and public contracts.

## Current source inventory

Counts below are from the current checkout. Production Go sources exclude tests, resources, and generated output. Helper/constants counts are production `.go` files below a path component named `helpers` or `constants`.

| Unit | Production Go files | Helper files | Constants files | Production Go paths changed in this phase |
|---|---:|---:|---:|---:|
| Foundation | 153 | 34 | 22 | 8 |
| Infrastructure | 53 | 5 | 8 | 19 |
| Registry | 104 | 5 | 20 | 18 |
| Audit | 254 | 40 | 52 | 9 |
| Integration | 217 | 12 | 29 | 53 |
| Identity | 714 | 88 | 79 | 81 |
| Launcher | 51 | 8 | 13 | 22 |
| **Total** | **1,546** | **192** | **223** | **210** |

The source-tree baseline in the original plan was 1,500 production files and 195 helper files. The current HEAD adds maintained production sources and the refactor removes/re-homes three helper files. There are **zero remaining standalone files named `constants.go`** under the six services or Launcher. No functions were found in production `constants` packages.

The [source audit index](helpers-constants-source-audit.tsv) lists every maintained production source file, whether it changed in this phase, helper declarations found in the file, and its reviewed fixed-value candidates. The [helper caller index](helpers-constants-helper-callers.tsv) lists production helper declarations/data and their production call sites. The [literal findings](helpers-constants-literal-findings.tsv) lists each remaining candidate with its disposition and reason. These indexes complement the implementation review; raw duplicate spellings were not treated as duplicate concepts.

## Service-by-service findings and changes

### Foundation

- Moved contact replacement query fragments into the contact repository's query constants owner and kept SQL argument ordering/transaction behavior stable.
- Named the event operation sentinel and kept event mutation behavior in the person change operation. Removed the unused event operation helper and reused Core UUID normalization for GID validation.
- Named Foundation bootstrap diagnostics. Retained the ServeMux method/path separator as required routing syntax.

### Infrastructure

- Moved broker environment keys, schemes, validation messages, regex patterns, and timeout defaults into Infrastructure configuration and NATS owners.
- Kept event metadata in the public Infrastructure messaging contract. Moved outbox SQL/query metadata to the repository and dispatch owners; named dispatch limits, lease/retry values, and log keys.
- Preserved transaction ownership and the public event-store/replay-source contracts.

### Registry

- Moved capability and authorization queries to their repository owners. Named capability limits, namespaces, duplicate-key handling, workload regexes, cache headers, and Registry diagnostics.
- Moved administrator bootstrap flags, SQL/lock values, timeout, and command output into the administrator/command constants owners; kept command execution in Registry.

### Audit

- Moved the Identity accessor failure message into Audit-owned error constants and retained the accessor's canonical error identity.
- Named activity catalog labels, bootstrap timeout, and activity conflict query limit at their owners.
- Removed the unused Audit route registration helper. Replay and receipt helpers remain in their owning components based on their production callers.

### Integration

- Named configuration/environment keys, callback paths and bounds, HTTP headers/query keys, OAuth/API values, provider regexes, MIME values, mail request/result limits, and provider timeouts at their Integration-owned config, provider, and external-service owners.
- Moved watch/reconciliation queries and message limits into their repositories; kept reconciliation and receipt behavior in the Integration service.
- Kept the Identity dependency behind the existing deferred typed client accessor. No business workflow or startup dependency was moved into Launcher.

### Identity

- Named permission/capability values, catalog descriptions, session and invitation limits, account/credential versions, authorization log fields, and proof/header/pattern values in Identity-owned packages.
- Moved account, approval, credential, invitation, session, and schema queries to repository query owners. GORM's shared `-1` pagination reset sentinel is now `repository/constants/query.GORMUnpaginatedValue`.
- Moved bootstrap-admin and RBAC-provision flags, DB URL keys, SQL, diagnostics, and command limits into their operation-owned constants packages.
- Promoted account-role preview composition to `services/accountrole/helpers`, reused the repository's role-ID helper, and moved invitation mail construction to the invitation operation. Removed unused account role helper code and duplicate preview wrappers.
- Cookie paths, headers, cache directives, and expiry values now live in `transport/cookies/constants`; tests now import that owner directly.

### Launcher

- Moved database environment/configuration keys, role/database diagnostics, SQL identity queries, pool defaults, HTTP/health values, middleware log keys, command flags, and lifecycle timeouts into Launcher composition constants packages.
- Kept Launcher limited to composition, transport, lifecycle, and observability mechanics. No service-owned route, permission, capability, or business policy was added to Launcher.

## Helper ownership and callers

The production tree currently has 192 helper files. The caller index records 344 function declarations across 187 files plus package-level sort/config/error values from the other five helper files, with their production references. The static caller scan found production references for 341 function declarations. Three unreferenced declarations are retained because they are interface/runtime hooks: Launcher cleanup methods are called through the cleanup interface, and `ResponseWriter.Unwrap` is consumed through Go's HTTP response-controller convention. No other production helper declaration was left without a caller in the scan.

Removed or consolidated unused/duplicate code includes Audit's route registration helper, Foundation's event operation helper, Identity's unused account role helper and preview wrappers, and Integration's unused self-test builder/mailbox error. Moved helpers remain in the nearest owning parent and tests now call the new owner directly; no compatibility wrapper was reintroduced.

## Remaining fixed-value review

The final call-argument review contains 280 individual candidate rows, all dispositioned in the literal findings index:

- 171 strings initialize a single named canonical error/sentinel in its existing error-owning package. They are not repeated call-site errors; the named error value and `errors.Is` identity remain the contract.
- 82 strings are code/message fields supplied to the owning immutable `constants/error` definition constructor.
- 22 empty CLI flag defaults mean “required input not supplied” and are validated after parsing.
- Five literals are structural syntax: the Go ServeMux method/path separator, regex capture and command argument indexes, and the empty JSON indentation prefix.

No unresolved candidate remains in that review. SQL, configuration keys, route/protocol values, log keys, regexes, capability/permission codes, error formats, and operational limits found in the implementation batches are named at their owners. Public annotation metadata, JSON tags, test fixtures, generated sources, and migration history remain governed by their existing contracts and were not moved.

## Verification

Passed on the current worktree:

- `make backend-build` — annotation generation and Platform executable build.
- `make backend-lint` — formatting lint, Platform architecture check, and Identity architecture check.
- `make backend-test` — all Platform packages and maintained tests with the generated annotation overlay.
- `bash scripts/backend/check-platform-architecture.sh` and `bash scripts/backend/check-identity-architecture.sh`.
- Core and Platform `backend/deployment/check-project-dependencies.sh` runs — module/package graph checks passed in both directions.
- `make school-backend-build`, `make school-backend-test`, `make internal-backend-build`, and `make internal-backend-test`.
- `git diff --check`.

## Non-critical technical debt and closure

- Canonical sentinel errors and error-catalog definitions keep their fixed messages/codes at the single owning initializer. Splitting those values into parallel constants would add indirection without reuse and could obscure the error identity contract.
- The remaining empty CLI defaults and Go/JSON/regex indexing or formatting tokens are structural values, not duplicated application settings.
- Three helper declarations remain without direct lexical callers because they are reached through runtime/interface conventions, as described above.
- Disposable PostgreSQL role/grant and transactional outbox checks were not rerun during this closure-only pass. The existing [service independence inventory](service-independence-inventory.md) records those checks, Identity RBAC integration, and cross-project lifecycle verification as passed.

No confirmed architecture violation, duplicate implementation, or hardcoded value with an existing equivalent constant remains open in this phase. No coverage-only work or CI threshold change was started.
