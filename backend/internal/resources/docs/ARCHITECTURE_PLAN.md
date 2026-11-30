# Phase 2 — Remaining architecture implementation plan

Status: PLANNED / BLOCKED by the structural gate in [Refactoring audit and execution plan](REFACTOR_AUDIT_PLAN.md). Baseline: phase1-refactor 2038028; work branch phase2-refactor. This document distinguishes confirmed examples, planned outcomes and areas requiring fresh source verification; it is not a claim of runtime readiness.

## 1. Scope and boundaries

Platform is a reusable technical capability provider: Registry, Foundation, Identity, Infrastructure, Integration and Audit. School and Internal Tool are independently deployable projects with their own business policy, credentials and databases. Platform must not contain School-specific workflows, persona vocabularies, routes or execution templates. Shared libraries remain domain-neutral (Core) or reusable Platform technical capabilities. Do not create future business modules or introduce compatibility layers for undeployed code.

Existing structure, Registry ownership, restricted workload authorization, project capability registration and much of RBAC are already implemented. Retain working behavior; audit current code and implement only genuine gaps. Earlier plans and README files may contain transitional or superseded statements. Source and actual runtime route registration are authoritative; docs must be reconciled. All P0 isolation/authorization findings identified during structural refactoring must be handled fail-closed immediately rather than waiting for new functionality.

## 2. Target dependency and trust boundaries

```text
School frontend -> School public/protected API -> authenticated typed client
Internal Tool frontend -> Internal Tool operator API -> approved typed execution adapter
                                              |
                                              v
                       Platform restricted provider APIs
                       Registry / Identity / Foundation / Integration / Audit
                                      |
                          Infrastructure messaging/outbox
```

No browser access to Platform business APIs. Each provider verifies exact workload, scope and delegated actor (where needed) independently. Registry owns immutable technical project/tenant identity, access state and generation; each consuming project owns its domain metadata. A tenant UUID is a lookup key, not authorization. Do not access another project's database or import its internal implementation; remote calls never share a local SQL transaction.

## 3. Ordered architecture implementation stages

| Stage | Deliverable | Prerequisites |
| --- | --- | --- |
| A0 | Re-inventory current gaps after structural gate R9 | Refactoring audit complete |
| A1 | Final Platform access, ownership and restricted route boundaries | A0 |
| A2 | Complete Identity/RBAC and project capability lifecycle | A1 |
| A3 | Generic Internal Tool project/tenant execution | A1, A2 contracts |
| A4 | Coordinated tenant provisioning and lifecycle | A2, A3 |
| A5 | Generic audit, event delivery and messaging boundaries | A1–A4 contracts; early event work may be needed for A3/A4 |
| A6 | Complete provider-owned APIs/SDKs, application wiring and independent library consumption | Contract owners settled; contract design starts A1 |
| A7 | Legacy removal, final architecture audit and docs | A1–A6 |
| V | Generation, builds, tests, coverage, CI, release-readiness review | A7 |

A0 must verify every item against current branch code, classify it as implemented / partial / missing / obsolete, and record exact files, risks and dependencies. Skip already-complete work after evidence. Implement coherent batches; update contracts and consumers together. Do not merge, publish or deploy without separate authorization.

### A1 — Platform API, scope and ownership closure
- Inventory actual annotated and registered Platform routes, including launcher dispatch and any separately mounted endpoints. Compare against existing restricted API manifest and School wrappers. Current source still shows public/protected controller group names in several providers; distinguish internal route labels from actual exposure before changing them.
- Establish exclusively restricted Platform business endpoints, private health exceptions and explicit verified provider callback ingress. Remove public/protected compatibility aliases only after application-owned wrappers and all callsites are updated.
- Workload credential must bind exact method, URI, audience, capability and project/tenant target; delegated actor proof binds project, tenant, account, session and live generation. No fallback from failed authentication or trust in arbitrary headers. Preserve cookie/CSRF protections at application edges.
- Verify project and tenant ownership at Foundation, Identity, Integration, Audit, Registry and messaging boundaries; ensure scoped persistence/search/replay prevents cross-tenant access and unscoped generated reads. Confirm immutable project mapping in Registry.
- Verify least-privilege grant administration, key validity/revocation and capability registration, and readiness/health routes.
- Acceptance: actual route inventory and call graph demonstrate private provider access, exact scope and independent provider checks; no unrestricted generic proxy, legacy bypass or cross-project SQL. Runtime proof deferred to V.

### A2 — Identity and project RBAC
- Review existing authorization snapshot/evaluator, registration ownership, tenant feature entitlements, delegation previews, draft role permissions, role activation/deactivation, assignment and approval execution. Phase 1 already centralized core permission registration/set and assignment policy; preserve rather than duplicate.
- Ensure project capability registration/enable/disable, tenant provisioning, effective permissions, role and assignment writes use consistent authoritative ownership and active entitlements. Retain explicit Platform-only capabilities and last-administrator recovery protections.
- Project owns persona vocabulary; School already has persona config outside Platform. Decide whether authoritative project registration/validation is required (personas are classification metadata, not grants); do not hardcode school personas in Platform.
- Ensure permission approval submission/execution rechecks requester/reviewer eligibility, immutable intent, role versions, scoped grants and lifecycle effects atomically; do not automatically broaden currently unsupported live-role changes.
- Separate actor authorization from workload authorization; preserve session invalidation, invitation/recovery protections and audit event delivery.
- Acceptance: one policy for project ownership and effective permission, no cross-project grants or platform-only tenant delegation, project-owned metadata, and explicit operation/approval lifecycle. Record remaining product decisions separately rather than silently expanding RBAC scope.

### A3 — Generic Internal Tool
Confirmed example: backend/projects/internal-tool/internal/app/entity/workflow.go still contains Approval.SchoolID; provisioning activation SQL uses school_id and SCHOOL scope. Internal Tool is independent, not a School-specific admin tool.
- Design typed execution context: environmentId, target level (PLATFORM / PROJECT / TENANT), projectId and tenantId as appropriate. Require exact ownership and forbid ambiguous combinations; scope is frozen in template/request/execution.
- Refactor template registration, immutable revisions, approval, bulk approval, execution, reconciliation, search, persistence/migrations, API DTOs, operator UI and grant configuration together. Eliminate school-specific generic workflow fields and legacy aliases (no production deployment); School-specific adapter contracts may retain School business names.
- Add project-specific typed adapter registration and deployment-owned allowlisted operation bindings. Never permit arbitrary origin, path or authorization header supplied by an operator. Bind requester/reviewer/executor grants and environment/target to exact operation.
- Retain distinct operator identity, L1/L2 workflow, independent review for sensitive mutations, optimistic versions, idempotency keys, no double dispatch, explicit UNKNOWN reconciliation and local immutable audit. Preserve fail-closed behavior for unbound adapters.
- Align Internal Tool backend/frontend structure with guidelines before expanding its functionality. Do not move project-specific operation logic into Platform.
- Acceptance: generic model supports multiple project/tenant targets without School-specific fields or shared credentials; existing School use cases become typed project adapters. Uncertain outcomes cannot auto-retry blindly.

### A4 — Unified tenant provisioning and lifecycle
Confirmed example: current provisioning stages REQUESTED, TENANT_CREATED, METADATA_VERIFIED, ACTIVATING, ACTIVATED do not explicitly gate Identity administrator/RBAC readiness.
- Design durable, idempotent orchestration keyed by project + immutable external reference + tenant ID. Suggested stages: REQUESTED → TENANT_CREATED_DISABLED → PROJECT_METADATA_VERIFIED → IDENTITY_ADMIN_PREPARED → RBAC_READY → ACTIVATION_APPROVED → ACTIVATING → ACTIVATED. Exact stages may change after verifying provider interfaces; state transitions and recovery semantics must be explicit.
- Registry creates disabled tenant once; project adapter registers business metadata; Identity provisions initial account/administrator, recovery capabilities and reviewed RBAC manifest. Define secure bootstrap/activation path for disabled tenants using narrowly authorized workload permissions; no broad disabled-tenant bypass.
- Verify each provider's authoritative evidence before advancing; no cross-project DB transactions, remote shell or synthetic user bypass. Freeze target/intent/version, separate keys per operation; maintain durable receipts.
- Only approve/activate when required metadata, account setup policy and RBAC readiness are established. Coordinate disable/enable ordering and session generation. Avoid requiring an active browser session before initial activation if that creates a circular dependency.
- Retry only idempotent/verified steps; report partial/unknown remote outcomes, reconcile using provider state and approved retries, never claim a distributed operation is atomic.
- Acceptance: tenant cannot become usable prematurely; explicit provisioning and recovery states, idempotent registration, independent database ownership and auditable lifecycle transitions.

### A5 — Audit, messaging and event architecture
- Finalize generic Audit ingestion contract with source-owned domain meaning, validated envelope/provenance/ownership, generic persistence, idempotency, semantic conflicts and replay rules. Move service-specific validation and event translation to respective producer. Do not trust a producer-supplied source name alone; workload/grant or authenticated topic ownership must bind source, project and tenant.
- Inventory existing Identity/Foundation/Integration event producers, Audit consumers, operator activity/receipt transport, project activity and mutation receipts. Replace obsolete source-specific projections only with coordinated producers/consumer changes preserving meaningful audit history and visibility.
- Define scoped event subjects and consumer policies, full durable event key, correlation/causation, outbox transaction, lease fencing, retry/dead-letter/replay and retention. Each project owns its local DB/outbox; no cross-project outbox writes. Shared broker remains transport, not authority.
- Ensure workers are lifecycle-managed, health covers backlog/blocked work, and monitoring/runbooks are explicit. External alerting and production deployment separate decisions. Avoid adding a new broker/storage technology unless justified.
- Acceptance: generic Audit can ingest another authorized project's event without adding domain-specific switch branches; producers validate business meaning, consumers enforce independent generic safety; no duplicate effects from retries.

### A6 — Contracts, typed SDKs and project/library boundaries
- Provider owns canonical OpenAPI/typed client contracts; reconcile each annotated/registered operation (including errors, PATCH presence, pagination, scope and proof requirements). Existing RESTRICTED_OPENAPI_STATUS.md describes incomplete contracts; verify current source rather than assuming every listed gap remains.
- Use supported @Client/@RequestLine and actual generated transport; maintain provider-owned schema and independent generated consumers, no duplicate hand-maintained contract library or internal imports.
- Update School public/protected wrappers and Internal Tool operation adapters; ensure identical envelope and auth behavior with explicit signed transport, timeouts, response limits, no credential forwarding and no accidental retries of mutations.
- Review independent project builds/config, frontend libraries/consumers and Go module boundaries. Maintain reproducible local dependencies until approved release; decide compiled frontend artifacts and Go private proxy/package release separately. Do not publish or rename namespaces without authorization.
- Acceptance: route-to-contract-to-client inventory complete; provider and consumer source ownership clear; no known stale contract paths or dependency cycles. Generated/build compatibility proof belongs to V.

### A7 — Final cleanup and architecture audit
- Re-enumerate all six Platform services, affected Core/Platform libraries, launchers, School and Internal Tool consumers. Review actual route exposure, project ownership, docs, config, migration and dependency boundaries.
- Remove superseded aliases, static grants, legacy route/config paths, redundant transport implementations and stale docs only after all references are migrated. Retain real security invariants, provider-specific ingress and required storage migrations. No fake backward-compatibility layers.
- Align resource docs, architecture diagrams, operator runbooks, API contracts and implementation status; record approved exceptions and deferred product/release decisions.
- Acceptance: all architecture findings closed or explicitly approved, no new undocumented functionality, no known School-specific business logic in Platform, no cross-project implementation or DB dependency. Source inspection is not runtime verification.

## 4. Separate verification phase V (not part of current work)

Once R9 and A7 gates are accepted, in order:
1. Run annotation validation and regenerate owned overlays and SDKs; inspect contract drift.
2. Run gofmt verification, lint, dependency/architecture checks and independent compilation of libraries and projects; frontend typecheck/build.
3. Run migrations against clean development databases and any supported upgrade path; verify constraints, idempotency, rollback/restore and transaction isolation.
4. Implement/update unit and integration suites in owner resource test folders; target requested 100% coverage and report actual coverage by package, not estimates.
5. Verify negative authorization cases, cross-project access, revoked keys/sessions, approval/last-admin guard, provisioning retries, outbox lease races, duplicate events and partial remote outcomes. Verify browser edge, CSRF, cookie isolation, PATCH semantics and provider callback protections.
6. Run CI, integration/load/regression suites, independent package consumer checks and readiness review. Keep checks enabled; no forced green.
7. Package publication, credentials, monitoring deployment, merge and production release require explicit separate decisions.

## 5. Tracking and reporting

Initial state: A0–A7 PLANNED, V NOT RUN. Do not mark stages complete until evidence is recorded. For each item track exact path, owner, existing behavior, dependency, decision, planned change, security/data invariants, commit, source review evidence and verification still pending. Report blockers and deviations explicitly.

References:
- [Multi-project refactor history](../../../../docs/engineering/MULTI_PROJECT_REFACTOR.md)
- [Restricted OpenAPI status](../../../../docs/engineering/api/RESTRICTED_OPENAPI_STATUS.md)
- [Shared library release candidates](../../../../docs/engineering/SHARED_LIBRARY_RELEASES.md)
- [Registry engineering documentation](../../../projects/platform/services/registry/internal/resources/docs/README.md)
- [Internal Tool engineering documentation](../../../projects/internal-tool/internal/resources/docs/README.md)
- [School engineering documentation](../../../projects/school/internal/resources/docs/README.md)

These references contain historical and transitional text. Reconcile with actual source before implementation. No architectural functionality, tests, release or deployment is completed by writing this plan.
