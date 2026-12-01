# Audit architecture

Audit owns event ingestion, activity persistence, storage diagnostics and replay. Its bootstrap registers `audit-storage` and `audit-replay` and the Audit database migration. Storage inspection lives in `internal/app/services/storage`; it reads PostgreSQL statistics in a read-only transaction and requires the exact database name. Estimates are not exact row counts. Replay reads retained published events from Infrastructure; preserve tenant/event identity checks and dry-run/apply safeguards.

Migrations are embedded from `internal/resources/migrations`. Run Platform command and Audit unit/integration tests before changes; integration tests require disposable PostgreSQL.

## Test resource layout

Service-owned test directories live under `internal/resources/tests/`, including unit and integration suites, helpers and mocks. Generated suites mirror the resource paths under `.generated/`.

## Occurrence ownership

The publishing service owns its operation allowlist, asset rules, actor requirements and version requirements through its `producer.Policy`. Audit validates the generic occurrence schema, including canonical source and activity tokens, UUIDs, tenant and envelope consistency, and deterministic version identities. The transactional producer checks the owning policy before enqueue. Consumption and replay require matching Infrastructure-bound producer provenance and tenant metadata. This relies on trusted in-process composition and controlled broker access, not cryptographic authentication of arbitrary publishers. Versioned and non-versioned occurrence identities both include source, so different services may use the same asset type and operation without sharing a logical identity.

## Projection mechanics

Registered Identity domain events and invitation delivery events validate and redact their typed payloads before constructing an activity. The common projection helper derives deterministic logical identity and the semantic digest, independent of the broker delivery ID. Occurrence events use the same finalization helper with a source-qualified key. Invitation delivery metadata excludes the tenant field; tenant ownership is stored on the activity itself. This changes invitation semantic digests relative to payloads that included an empty tenant field; rebuild disposable development Audit projections if necessary. The remaining domain-specific schema registrations, invitation lifecycle validation and Identity redaction still reside in Audit and must be moved to the owning service in a subsequent change.

## Typed publication ownership

Every producer is bound to a trusted service policy. Typed domain events require an explicit ValidateEvent callback; an absent callback denies publication. Identity owns its event-type allowlist and invitation delivery lifecycle (purpose, operation, attempt, reason and retry scheduling). Audit retains transport/schema validation and allowlisted projection fields until typed projection contracts are generalized. Both consumption and replay require canonical source metadata and Infrastructure-bound producer provenance for every registered event, not just occurrences. Existing development events without provenance cannot be replayed; do not bypass this check.

## Normalized typed projections

Typed events are validated and redacted by the owner-supplied ProjectEvent policy before entering the transactional outbox. The original envelope's event identity, event type, aggregate, project and timestamp are retained, but its data is replaced with a generic Projection object. Audit has no Identity snapshot or invitation lifecycle projector; it validates the normalized contract, enforces source/type and tenant authority, canonicalizes details, and derives logical identity and semantic hashes. Delivery and replay process exactly the normalized payload. Event topic registrations and the public invitation payload contract remain to be extracted. Raw development events from before this change are not supported; reset disposable outbox and Audit data together. Versioned typed logical identities now include the source, and semantic hashes include all projected identity fields.
