# Platform Mapper Refactor Inventory

**Target branch:** `refactor-next`  
**Reviewed baseline / starting HEAD:** `0fbafb081541a3c062d9438d79d26bda3aadf9d7`  
**Final tree:** implementation changes are uncommitted on the same branch; no history was rewritten.  
**Status:** mapper phase complete; no confirmed mapper or generator gap remains in the defined scope.

## Final inventory

The 14 resource packages contain 36 maintained mapper Go sources: Foundation 4, Identity 10, Infrastructure 2, Integration 2, Audit 12 and Registry 6. Every resource root contains only `<resource>.go`; shared Audit `mappers/helpers/` remains outside resource roots. There are three justified composite `input/` packages: Foundation PersonResponse, Audit ProjectActivity EntityInput and Audit Receipt EntityInput.

The source contracts declare 29 projection/adapter methods. The annotation generator emits 23 methods to 13 owner-local implementation packages. Six interface methods remain handwritten for specific reasons listed below. The generator was not expanded for multi-input signatures, collections, scalar results or fallible methods.

| Service / resource | Maintained files | Generated methods | Handwritten interface methods and reason |
| --- | --- | --- | --- |
| Foundation `person` | `person.go`, `impl/person.go`, `helpers/contacts.go`, `input/input.go` | `MapPersonResponse`, `ToContactResponse`, `ToPersonErrorMetadata` | `ToPersonResponse` preserves the existing two-argument caller contract and adapts to the generated projection's typed composite input. `ToPersonGID` was removed; all callers read the typed `GID` field. Two private expression adapters preserve `NullableString` and existing contact grouping behavior. |
| Identity `account` | `account.go`, `impl/account.go`, `helpers/roles.go` | `ToResponse`, `ToSnapshot`, `ToMetadataSnapshot` | None. Two private expression adapters preserve existing secondary-role decoding and nullable tenant representation. |
| Identity `accountrole` | `accountrole.go`, `impl/accountrole.go` | `ToAssignment` | None. |
| Identity `approval` | `approval.go`, `impl/approval.go` | `ToSummary`, `ToDetail`, `ToSnapshot` | None. `ToDetail` explicitly maps the embedded Summary and copies raw intent. |
| Identity `role` | `role.go`, `impl/role.go`, `helpers/personas.go` | `ToDetail` | None. A private receiver adapter invokes the existing defensive persona copy helper. |
| Infrastructure `messaging` | `messaging.go`, `impl/messaging.go` | None | `ToEntity` remains explicit because metadata JSON serialization is fallible. It uses caller-supplied time, preserves scope extraction, payload behavior and the existing pending status. |
| Integration `connection` | `connection.go`, `impl/connection.go` | `ToResponse`, `TestToResponse` | None. Existing generated projections retain their explicit public-field allowlists. |
| Audit `activity` | `activity.go`, `impl/activity.go` | `ToResponse` | `ToResponses` is the small collection wrapper over the shared nil-preserving `MapResponses` helper. |
| Audit `projectactivity` | `projectactivity.go`, `impl/projectactivity.go`, `input/input.go` | `MapEntity`, `ToResponse`, `ToInput` | `ToEntity` adapts the existing trusted project/workload arguments into the composite input. A private timestamp adapter retains UTC and microsecond truncation. |
| Audit `receipt` | `receipt.go`, `impl/receipt.go`, `input/input.go` | `MapEntity`, `ToResponse` | `ToEntity` adapts verified scope and the validated body into the existing composite input. Private adapters preserve UTC/microsecond precision and decimal `int64` formatting. |
| Audit `storage` | `storage.go`, `impl/storage.go` | `ToResponse` | `ToResponses` is the small collection wrapper over `MapResponses`. |
| Registry `project` | `project.go`, `impl/project.go` | `ToResponse` | None. |
| Registry `tenant` | `tenant.go`, `impl/tenant.go` | `ToResponse` | None. |
| Registry `workload` | `workload.go`, `impl/workload.go` | `ToResponse` | None. |

Generated sources appeared under the owning service's `.generated/internal/app/mappers/<resource>/impl/zz_mappers.gen.go` locations and compiled through the annotation overlay. The ignored generated sources and overlay are not part of the change.

## Generator changes

- Destination discovery now accepts explicit mappings for named embedded struct fields, including qualified embeddings. The embedded value is assigned as one keyed destination field; promoted fields are not flattened. Pointer and generic embeddings remain rejected as unsupported. Unexported and duplicate destination fields fail closed.
- Mapper discovery derives the owning service from the resource directory. A generated destination must be under that exact `<module>/services/<service>/` path segment, so `services/demo` cannot map into `services/demo-other`. Same-service DTO, entity, event snapshot and repository projection types remain allowed.
- The multiple-mapper diagnostic now says “per resource package.” Existing one-input, one-result constraints and strict explicit mapping completeness remain unchanged.
- Foundation uses a typed composite input rather than a new multi-input generator feature. Audit continues to use its existing trusted-scope composite inputs. This keeps the generator narrowly scoped.

Core regression tests cover embedded-field mapping, unsupported pointer embeddings, missing/duplicate mappings, malformed imports, foreign service destinations, adjacent service-name boundaries, same-service destinations and generated output. The actual Platform build type-checks the generated Approval and ProjectActivity projections.

## Caller, behavior and ownership review

- Registry controllers now receive their resource mapper through existing constructors; Registry bootstrap constructs each mapper once and injects it. The service calls, authorization verifier, route policies, status handling and HTTP result selection are unchanged. No obsolete package-level `ToResponse` remains.
- Foundation callers use the typed request field for GID access. Its existing two-input response calls remain compatible through the adapter. Contact order, non-nil email/phone lists, unsupported-type filtering, contact flags, nullable middle name, status conversion and timestamps are preserved.
- Approval `ToDetail` remains a pure projection used after existing scoped visibility and intent verification. The embedded Summary is mapped explicitly. Raw payload is copied with the same nil/empty behavior as the former handwritten implementation. Summary and event snapshot allowlists still omit intent, reason, idempotency and integrity fields.
- Audit ProjectActivity scope continues to come from the trusted caller; response embedding preserves flattened JSON. Receipt scope is likewise supplied from the verified target, not the request body. Timestamp UTC conversion/truncation and previous-version string conversion are unchanged.
- Infrastructure's repository still validates and binds execution scope before mapping/persistence. `ToEntity` keeps JSON serialization, metadata keys, payload behavior, caller-supplied timestamp and pending status unchanged; no clock read or transaction moved into the mapper.
- Identity Account, AccountRole and Role plus Integration Connection retain their already generated field allowlists. Tests and code review confirm no credential/token/private provider material was added to public projections. Existing slice/pointer and nil/empty semantics were retained.
- Activity and Storage collection wrappers preserve nil input as nil and non-nil empty input as an allocated empty response. Activity raw JSON and optional pointers keep their existing assignment semantics.
- No API, event, persistence, migration, schema, authorization, transaction or cross-service contract changed.

## Regression tests

- Registry tests assert all mapped fields and exact JSON, including status/version/timestamps and both nil and present optional Workload ProjectID.
- Foundation tests assert grouped contact order, unsupported contact filtering, primary/verified flags, omitted empty middle name, non-nil empty contact lists and exact JSON.
- Approval tests assert detail payload copy isolation and summary redaction; existing projection tests continue to cover Summary, Detail and Snapshot fields.
- Audit tests assert Activity redaction/raw JSON/collection nil semantics, ProjectActivity verified scope/flattened response/UTC microsecond precision, Receipt scope/version/timestamp/JSON, and Storage statistics/collection semantics.
- Infrastructure tests assert scope metadata, serialized metadata, payload, caller time, pending status and nil metadata encoding.
- Role tests assert enum string conversion, persona copy isolation and non-nil empty personas. Existing Account, AccountRole and Integration mapper tests continue to verify secondary-role normalization, assignment projection, connection/test result fields and credential exclusion.

## Verification evidence

All commands below ran sequentially against this working tree. Annotation generation and target checks ran through the repository scripts; no generated files were manually edited.

| Check | Result |
| --- | --- |
| `make backend-build` | Pass; annotations validated, all code generated, overlay created, Platform binary built. |
| `make backend-test` | Pass; full Platform and Core package test graph, including new mapper and generator tests. |
| `make backend-lint` | Pass; formatting, Platform import-boundary and Identity architecture checks. |
| Focused Core mapper generator suite | Pass: `go test -overlay=../../projects/platform/.generated/overlay.json ./annotation/internal/resources/tests/unit-test/generators/mappers/...` from `backend/libs/core`. |
| Focused service mapper suites | Pass for Registry, Foundation, Identity, Infrastructure, Integration and Audit using the generated Platform overlay. |
| `make school-backend-build && make school-backend-test` | Pass. |
| `make internal-backend-build && make internal-backend-test` | Pass. |
| `make platform-lib-test` | Pass. |
| Dependency checker from Platform, Core, Platform library, School and Internal Tool module roots | Pass for all five module/package graphs. |
| `git diff --check` | Pass after the final inventory update. |
| Live production database / CI | Not run. No migration or live database behavior was changed. |

Mapper work is complete. Repository refactoring and other phases are outside this inventory and were not started.
