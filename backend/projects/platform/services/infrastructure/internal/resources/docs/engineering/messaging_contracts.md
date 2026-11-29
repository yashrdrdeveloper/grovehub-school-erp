# Infrastructure Messaging — Shared Contract

## Public capability

`services/infrastructure/client/messaging` owns the public contracts:

| Type/file | Purpose |
|---|---|
| `Event` in `client/messaging/messaging.go` | Pending outbox event ID, topic, payload, metadata |
| `Message` and `Handler` in `client/messaging/messaging.go` | Transport-neutral broker delivery DTO and callback |
| `PublishOptions` in `client/messaging/messaging.go` | Per-message database persistence choice |
| `Publisher` in `client/messaging/messaging.go` | Minimal typed direct-publish contract |
| `Config`, `FromEnv`, `Validate` in `internal/app/config/messaging/messaging.go` | Required provider/URL/queue/durable configuration |

Consuming services import only `services/infrastructure/client/messaging`; no separate platform messaging library is required. The Infrastructure service owns concrete NATS and PostgreSQL implementation, not the shared contract.

## Delivery choice

`Persist:false` means direct publish without a PostgreSQL outbox row; `Persist:true` means the Infrastructure service queues an outbox event. **Atomicity exists only when the call participates in the business transaction.** A pending event and a broker ACK are not the same guarantee; consumers must handle duplicate delivery.

## Replay ownership

The read-only replay source requires a project ID, tenant ID and event ID.
Only SENT records with matching persisted project and tenant columns are
returned. The composite primary key is `(scope_level, project_id, tenant_id,
event_id)`. Empty IDs represent non-applicable ownership at platform or project
level, not unspecified execution. All delivery mutations use this full key;
completion also checks the current attempt and unexpired lease. Retention deletes
only matching SENT rows by full identity. Missing or mismatched ownership is unavailable; no unscoped lookup
exists. The calling domain must independently validate the original envelope.
The outbox requires verified execution for every enqueue, including explicit
platform operations, and rejects conflicting or unverified ownership claims.
The caller cannot assign a project or tenant by supplying headers alone.
There is no unscoped enqueue fallback. Public direct publication requires a
verified system or workload execution with the exact `messaging.publish.<topic>`
capability; wildcard subjects are rejected. The internal dispatcher alone uses
the raw transport, after reading scoped durable rows. JetStream message IDs
are derived from the full event identity. The local broker now requires a generated service-account password and a
configured subject allowlist. Production must provision an equivalent private
broker and credential. The shared broker account deliberately grants
Infrastructure JetStream control-plane access; it is not per-tenant broker
credential isolation. No project or tenant may receive that credential.

Infrastructure owns the only outbox migration; Foundation does not create or
copy an earlier outbox. Recreate development databases for the clean schema.

## Configuration

`FromEnv` reads `GROVEHUB_MESSAGING_PROVIDER`, `GROVEHUB_NATS_URL`, `GROVEHUB_NATS_QUEUE_GROUP_PREFIX` and `GROVEHUB_NATS_DURABLE_PREFIX`. No fixed production endpoint is embedded in the library. Validate before building runtime dependencies. Anonymous URLs are rejected. The Infrastructure credential must be supplied as URL-encoded username/password; remote brokers require `tls://` with a trusted server certificate. Plain `nats://` is allowed only for loopback. Local startup scripts supply generated credentials automatically. Readiness now checks authenticated JetStream account access, not merely whether a TCP port is open.

## SRP restrictions

- Shared events are transport-neutral and contain opaque payload bytes.
- This package cannot define specific domain event types, names or business status transitions.
- It cannot import NATS, Watermill, GORM repository internals or a business service.
- Never place audit event retention or broker worker scheduling in the DTO library.
- Every public type change is a cross-module contract change; update consumers and tests.

## Verification

Test env parsing, required-field validation, generated event ID propagation at the runtime boundary, defensive copies of payload/metadata, direct/persistent behavior, and compile-time compatibility with public client aliases.
