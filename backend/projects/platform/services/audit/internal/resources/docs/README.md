# Audit service

Audit event ingestion, storage diagnostics and controlled replay.

`main.go` exposes the typed bootstrap and transitional compatibility functions. Public client contracts live under `client/`; implementation is under `internal/app`.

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

Grant the calling workload audit.receipt.write or audit.receipt.read on the
exact tenant target in Registry. The verified workload ID is recorded from
the execution context; ownership and workload identity cannot be supplied
in the JSON body. Receipt resource type, resource ID and operation are generic.
Writes are immutable and idempotent for identical payloads and workload;
different content using the same project, tenant and execution ID conflicts.
Reads use the full composite ownership key and recheck the returned record.
A receipt records an authenticated workload assertion, not independent proof
that the underlying resource mutation actually occurred.

The new table audit.mutation_receipts is separate from the legacy school
receipt table. The old endpoints, tables and gateway strategies still exist
until the School and Internal Tool callers have been migrated. Existing
operator activity and event ingestion schemas are unchanged. This step uses
explicit restricted route registration to compose provider middleware with
the legacy generated router; annotation-generated scoped receipt clients and
search are not implemented yet. No legacy data is copied automatically.
