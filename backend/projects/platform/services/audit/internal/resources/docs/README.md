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
methods are annotation-generated. Construct the client using audit.NewReceiptClient
with an explicitly authenticated handler.
A receipt records an authenticated workload assertion, not independent proof
that the underlying resource mutation actually occurred.

The generic receipt table is the sole provider receipt storage. School-specific
receipt routes, entities and migration scripts have been removed. Existing local
development databases using the deleted migration versions must be rebuilt.
The project callers and generated SDKs must be migrated to the scoped contract.
