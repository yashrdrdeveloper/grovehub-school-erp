# Audit service

Audit event ingestion, storage diagnostics and controlled replay.

`main.go` exposes the typed bootstrap and explicit service client capabilities. Public client contracts live under `client/`; implementation is under `internal/app`.

## Documentation

- [Engineering](engineering/README.md)
- [Product](product/README.md)

Test suites, fixtures, helpers and mocks belong under `internal/resources/tests/`. Unit and integration tests remain separated by suite type.

## Generic scoped mutation receipts

Run the Audit migration before enabling Registry-backed routes. With
PLATFORM_REGISTRY_AUDIENCE configured, the launcher mounts these restricted
provider-owned operations:

- POST /audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts
- GET /audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts/{executionId}
- POST /audit/restricted/projects/{projectId}/tenants/{tenantId}/mutation-receipts/search

Grant the calling workload audit.receipt.write or audit.receipt.read on the
exact tenant target in Registry. The verified workload ID is recorded from
the execution context; ownership and workload identity cannot be supplied
in the JSON body. Receipt resource type, resource ID and operation are generic.
Writes are immutable and idempotent for identical payloads and workload;
different content using the same project, tenant and execution ID conflicts.
Reads use the full composite ownership key and recheck the returned record.
Search requires a tenant target, supports resource type, resource ID and operation
filters, and uses bounded pagination. All three routes and in-process client
methods are annotation-generated. Construct the client using `audit.NewClient(handler).Receipt()` with an
explicitly authenticated handler. Project activity uses
`audit.NewClient(handler).ProjectActivity()`. The transactional producer remains
available through `audit.NewProducer(store)`.
A receipt records an authenticated workload assertion, not independent proof
that the underlying resource mutation actually occurred.

The generic receipt table is the sole provider receipt storage. School-specific
receipt routes, entities and migration scripts have been removed. Existing local
development databases using the deleted migration versions must be rebuilt.
School publishes rename and lifecycle receipts using the generic OpenAPI
contract and its explicit project/tenant workload grant. Internal Tool searches
through POST /internal/protected/mutation-receipts/search, with mandatory
projectId and tenantId. L2 operators can search only scopes granted to the
configured reader workload. Receipt history is available to explicitly
authorized workloads even for disabled targets; browser/delegated actors are
not accepted. The old school activity-check adapter is removed; a generic
activity-existence operation must wait until event storage has project ownership.

The previousVersion read field is a decimal string to avoid JavaScript
precision loss. Rebuild the Registry and Audit development databases, then
run make generate-clients in School and Internal Tool before building.

## Generic project activity ledger

The old operator activity routes, schema, project-specific operation allowlist
and static gateway strategies are removed. Project activities are immutable
workload assertions, distinct from tenant event ingestion. Use:

- POST /audit/restricted/projects/{projectId}/activities
- POST /audit/restricted/projects/{projectId}/activities/search

Registry requires an exact PROJECT grant of audit.project-activity.write
or audit.project-activity.read. The storage identity is (project_id,event_id).
The workload ID comes only from verified execution context; actor ID is an
assertion by the publishing workload, not an independently authenticated user.
A conflicting retry is rejected, including an attempt by a different workload.
Search results are bound to the exact project; tenant grants cannot be used
to access this ledger. Operations are bounded uppercase identifiers, not an
Internal Tool-specific enumeration.

The Internal Tool stores its own workflow events in its independent database.
Its central relay and reader require INTERNAL_TOOL_PROJECT_ID and independent
INTERNAL_TOOL_AUDIT and INTERNAL_TOOL_AUDIT_READ credentials (each prefix
has ORIGIN, KEY_ID, PRIVATE_KEY, AUDIENCE, ISSUER and SUBJECT). Register their
public keys and exact project grants in Registry. A reader's project is fixed
by deployment configuration, not a browser parameter. The user-facing search
is POST /internal/protected/project-activities/search, restricted to L2.

The existing tenant event ingestion pipeline is a separate refactor target.
Regenerate consumer SDKs and annotation overlays and rebuild development
databases before running the new tests.

## Domain event registration

The immutable event catalog binds each versioned event type to exactly one
broker topic and one schema-specific projector. All subscriptions,
transactional publication, ingestion and replay use this single catalog.
New definitions are trusted code registrations; a message cannot register
its own event type. The catalog rejects duplicate types or topics, malformed
envelopes and inconsistent projection identities. Projectors still perform
their existing narrow payload projection and operation validation, so the
catalog does not authorize arbitrary JSON persistence.

The catalog requires an explicit projectId in every Audit domain envelope.
The original Audit migration definitions now include project ownership in
activity IDs, source receipts, replay foreign keys and indexes. Recreate
development databases; no compatibility migration is supported.

The transactional Audit producer requires an exact tenant execution context
matching the envelope, and Record derives the project from that context.
The existing direct domain publishers, bootstrap workers, and authenticated
session adapters must be migrated to provide trusted project ownership;
until then those paths reject publication or search. Broker messages do not
independently prove the publishing workload's ownership. Broker authorization
and ownership verification remain outstanding.

Replay requires --project-id in addition to --tenant-id, --event-id and
--database. The original published envelope must match both ownership IDs.
Infrastructure replay now requires project and tenant metadata as well as the
published outbox event ID. Audit independently checks the original envelope.
The outbox primary key remains globally unique; mandatory trusted ownership
at general-purpose enqueue and broker authorization are separate changes.
