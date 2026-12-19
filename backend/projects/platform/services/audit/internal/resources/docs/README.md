# Audit service

Audit owns generic activity ingestion, scoped workload assertions, immutable mutation receipts, storage diagnostics and controlled replay. It is project-independent.

`main.go` exposes the typed bootstrap and explicit service client capabilities. Public client contracts live under `client/`; implementations live under `internal/app/`. Documentation, migrations and tests belong under `internal/resources/`.

## Documentation

- [Engineering architecture and boundaries](engineering/architecture.md)
- [Product and operator responsibilities](product/README.md)

## Transport and ownership

Audit publishes and consumes the single `audit_activity` topic. Occurrences use `audit.activity.occurred.v1`; other source-qualified event types carry the normalized, redacted projection contract. Trusted composition supplies the owning service policy via `audit.NewProducer(store, policy)`. Publication requires a matching tenant execution scope and an active transaction. Consumer and replay verify envelope identity and canonical ownership metadata independently.

The protected activity search route is POST /audit/protected/search. It requires the authenticated project and tenant; self-search additionally requires the authenticated subject account. The service never infers self-visibility from asset type.

## Restricted HTTP capabilities

| Operation | Route | Scope |
| --- | --- | --- |
| Write project activity | POST /audit/restricted/projects/{projectId}/activities | Project |
| Search project activity | POST /audit/restricted/projects/{projectId}/activities/search | Project |
| Write mutation receipt | POST /audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts | Tenant |
| Get mutation receipt | GET /audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts/{executionId} | Tenant |
| Search mutation receipts | POST /audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts/search | Tenant |

Registry grants must match the exact target and capability: audit.project-activity.write, audit.project-activity.read, audit.receipt.write or audit.receipt.read. Workload identity comes from verified execution context, not caller-supplied JSON. Writes are immutable; equivalent retries are accepted and conflicting retries rejected. Read paths verify scope and bounded pagination. Receipt reads retain authorized inactive-target access. A workload assertion is not independent proof that the asserted business mutation occurred.

Use `audit.NewClient(handler).ProjectActivity()` or `audit.NewClient(handler).Receipt()` with an explicitly authenticated handler. The generated HTTP clients do not bypass route authorization. The receipt previousVersion response is a decimal string.

## Operator commands

The bootstrap registers `audit-storage` and `audit-replay`. Storage inspection uses a read-only transaction and checks the exact database name. Replay requires project, tenant and original event identity, verifies the retained Infrastructure publication and defaults to dry-run; persistence requires explicit apply and an operator label.

## Development

Run the Audit migration before starting runtime or restricted routes. Do not commit generated code; regenerate the owning platform annotation overlay before compilation. Unit and integration suites remain separated under `internal/resources/tests/`. Integration verification requires disposable PostgreSQL. The old per-event topics and unscoped payloads are not supported; reset only disposable development data when necessary.

Project-specific routes, deployment credentials and business rules belong to their owning projects, not this platform service.

## Phase 2 verification

Use `make backend-format FORMAT_SCOPE=audit` for the Audit-only project formatter and `bash scripts/backend/format/go.sh audit --check` for its lint mode. The Phase 2 Audit architecture workflow checks tracked Audit Go files with gofmt and generates the shared annotation overlay, then compiles Audit packages independently of the platform executable. Formatting differences are attached as a patch for review; the workflow never pushes source changes. Unit and integration test execution and coverage improvements are separate follow-up work.
