# Foundation — Person Events and Search

This file contains **module-specific** details. Generic [events](../../../../../../../../../docs/engineering/backend/events.md) and [search](../../../../../../../../../docs/engineering/backend/searchDetails.md) rules remain shared.

## Changed event

- **Type:** `foundation.person.changed.v1`
- **Topic:** `foundation_person_changed`
- **Payload:** `{operation, old, new}` inside a generic event envelope.
- **Operations:** `CREATED`, `UPDATED`, `DEACTIVATED`.
- **Semantics:** Creation has `old = null`; updates and deactivations carry full old and new Person response snapshots. No computed diff is included.
- No event on a no-op update or idempotent replay. A deactivation emits only `DEACTIVATED`.
- There is no Person `DELETED` event today.

The event producer is under `internal/app/events/producers/person/`, with Changed pipeline and strategy owned by the Person aggregate. `EventStore.Enqueue` writes to `infrastructure.messaging` inside the Person transaction. Infrastructure asynchronously publishes the pending row; consumers must deduplicate by `eventId` and order by aggregate version if required. Full contact snapshots include PII, so consumers must be authorized and raw payloads must never be logged.

### Publication ownership

The Foundation Audit policy lives exclusively at `internal/app/events/auditpolicy/`. Its activity validator is private and is passed to the Audit producer only by Foundation bootstrap; the public Person client exposes no Audit policy.

The production pipeline is explicitly bound to the Foundation source and rejects publication outside an active mutation transaction. Both domain and account-attributed Audit occurrences use the same Infrastructure outbox. Verified tenant USER execution requires an Audit client and uses its authenticated principal ID and authorized target tenant. Platform, project and non-user executions publish only the domain event; no account or tenant is fabricated. Audit activity contains identity and version metadata, not Person snapshots.

## Search projection

Person stores a rebuildable `search_details` text projection. The canonical Person and Contact tables are authoritative; the projection is for free-text matching only. Create and Update rebuild it using the aggregate in memory and persist it in the same transaction.

## Allowed search fields

Person scalar fields include `gid`, `firstName`, `middleName`, `lastName`, `status`, `createdAt` and `updatedAt`. Contact relation filters include `contacts.email`, `contacts.phone`, `contacts.primaryEmail`, `contacts.primaryPhone`, `contacts.verifiedEmail` and `contacts.verifiedPhone`.

The resource validator owns the exact operator/value allowlist. Shared search field constants are used by validation and cursor extraction. The repository retains literal field keys and cursor expressions required by the static annotation generator. `repository/person/helpers/search/` supplies trusted table expressions and joins to the generic search capability. The repository accepts only a validated typed search query; the service hydrates related contacts in batch before returning a response. Opaque cursor pagination is mandatory; never accept direct SQL expressions or client-defined offsets.

## Verification

Test event snapshots and once-only emission, rollback without queued event, contact PII logging policy, projection consistency after contact replacement/clear, relation filters, sorting ties, invalid cursor, and repeated forward pagination. Use the live OpenAPI contract as the source for JSON shapes and response envelopes.
