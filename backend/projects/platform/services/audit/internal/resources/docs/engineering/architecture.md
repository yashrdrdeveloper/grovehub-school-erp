# Audit architecture

Audit owns event ingestion, activity persistence, storage diagnostics and replay. Its bootstrap registers `audit-storage` and `audit-replay` and the Audit database migration. Storage inspection lives in `internal/app/services/storage`; it reads PostgreSQL statistics in a read-only transaction and requires the exact database name. Estimates are not exact row counts. Replay reads retained published events from Infrastructure; preserve tenant/event identity checks and dry-run/apply safeguards.

Migrations are embedded from `internal/resources/migrations`. Run Platform command and Audit unit/integration tests before changes; integration tests require disposable PostgreSQL.

## Test resource layout

Service-owned test directories live under `internal/resources/tests/`, including unit and integration suites, helpers and mocks. Generated suites mirror the resource paths under `.generated/`.

## Occurrence ownership

The publishing service owns its operation allowlist, asset rules, actor requirements and version requirements through its `producer.Policy`. Audit validates the generic occurrence schema, including canonical source and activity tokens, UUIDs, tenant and envelope consistency, and deterministic version identities. The transactional producer checks the owning policy before enqueue. Consumption and replay require matching Infrastructure-bound producer provenance and tenant metadata. This relies on trusted in-process composition and controlled broker access, not cryptographic authentication of arbitrary publishers. Versioned and non-versioned occurrence identities both include source, so different services may use the same asset type and operation without sharing a logical identity.
