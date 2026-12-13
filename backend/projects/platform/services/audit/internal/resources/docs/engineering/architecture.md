# Audit architecture

Audit owns event ingestion, activity persistence, storage diagnostics and replay. Its bootstrap registers the audit-storage and audit-replay commands and the Audit database migration. Storage inspection reads PostgreSQL statistics in a read-only transaction and requires the exact database name. Estimates are not exact row counts. Replay reads retained published events from Infrastructure and supports dry-run and apply with tenant and event identity checks.

The protected tenant search route keeps the browser session and Audit permission checks. Its `/audit/restricted/search` compatibility route is registered by Audit and requires a live delegated Registry grant plus an independently verified Identity session. Audit obtains session verification and permission registration/evaluation through its Identity accessor; Launcher supplies only those typed dependencies.

## Publication ownership

Trusted composition binds each producer to its service policy and Infrastructure event source. The owning service controls its operation allowlist, asset rules, actor requirements, version requirements and safe fields. Occurrences require ValidateActivity; typed events require ProjectEvent. A missing policy callback denies publication.

Typed domain events are validated and redacted by ProjectEvent before entering the transactional outbox. The original envelope's event identity, event type, aggregate, project and timestamp are retained, but its data is replaced with the generic Projection contract. Identity owns its snapshot and invitation delivery schemas. Audit does not import service-specific DTOs or lifecycle rules.

## Unified activity transport

Audit publishes and consumes exactly one topic, audit_activity. The canonical event-type header must match the envelope. Occurrences use the Audit-owned occurrence type; other versioned types use the normalized projection and a source-qualified event type. Audit does not maintain a per-service event or topic registration list.

Live ingestion and replay validate the envelope, canonical source and operation tokens, UUIDs, tenant scope and Infrastructure-bound producer provenance. This relies on trusted in-process composition and controlled broker access, not cryptographic authentication of arbitrary publishers. Invalid event-type headers use a bounded rejection label.

Readiness and delivery metrics track the single transport topic, avoiding event-type cardinality growth.

## Projection identity

Audit derives deterministic logical IDs and semantic digests independently of broker delivery IDs. Versioned and occurrence identities include source. Typed projection details must be JSON objects and are canonicalized before hashing. Actor, person and subject account fields participate in typed semantic hashes. Original sensitive domain payloads are not retained in the Audit outbox.

## Development and verification

Previous raw typed events, old per-event topics and events lacking provenance are not supported. If needed, reset disposable development outbox, broker and Audit data together; do not bypass ownership checks or erase non-disposable records.

Migrations are embedded in internal/resources/migrations. Service-owned unit and integration suites, helpers and mocks live under internal/resources/tests; generated suites mirror resource paths under .generated. Compile, regenerate annotations and run the platform command and Audit/Identity tests before deployment. Integration tests require disposable PostgreSQL.

## Annotation ownership

Entities use Entity for table names, repositories use Repository for ownership, and concrete services and validators use the checked Service and Validator markers. Project activity and mutation receipt entity construction use generated Mapper/Mapping methods with single typed internal inputs assembled from verified scope and validated payloads. Timestamp normalization remains an explicit mapper helper. Embedded response mappings and slice mappings remain maintained Go because the current mapper generator does not support those targets. Scoped search, transactional persistence, producer provenance, subscription lifecycle and bootstrap wiring remain explicit; annotations do not implement authorization or transaction guarantees. Generated files must be reproduced through the owner overlay, not committed as maintained source.

## Restricted activity and receipt operations

Project activity write/search and mutation receipt write/get/search use resource-owned typed operation chains. Each operation declares its flow state and strategy interface; concrete strategies authorize the verified workload, validate inputs, execute the scoped repository and map the response. Write strategies retain the verified workload ID in flow state. Read strategies verify every returned row, including pagination lookahead, before response mapping. Service implementations compose these operations using shared resource validators and mappers. Authorization and error mappings remain explicit; the chain annotation is checked metadata, not an authorization mechanism.

## Bootstrap and runtime lifecycle

The build implementation checks typed dependencies and repository-owned schema readiness before constructing services, the protected controller and monitoring. Repository and service graphs expose interfaces; no migration runs during runtime startup. Runtime owns cancellation, joining and idempotent shutdown. The probe and consumer implement a private worker contract and own their respective loops. The consumer depends on a typed delivery processor, uses the unified topic, and reports delivery outcomes and subscription readiness. Process is the single internal delivery entry point; no error-only Handle wrapper remains. Dependency probing retains a bounded timeout. Restricted controller registration remains separate and requires the distinct owner mux and explicit workload verifier. The public bootstrap, producer, client and replay contracts remain unchanged.

## Controller transport boundary

All three controller groups keep annotated route interfaces and concrete implementations that return the interface. Restricted resource controllers select explicit authorization policy, timeout, body limit and error definitions; a shared Audit-local runner performs live authorization before strict binding and decoding. Project activity remains project-scoped with a 4 KiB body limit; mutation receipts remain tenant-scoped with a 64 KiB body limit and authorized inactive-target access. Both retain five-second deadlines and strict query handling. The protected activity search keeps its existing cache and decoding behavior. Resource validators remain in the service operation chains, preserving authorization-before-business-validation for direct service calls. Route annotations generate route registration, not authentication or authorization.

## Repository boundaries

Each repository exposes its existing narrow interface and keeps construction separate from operation implementations. Activity insertion and source receipt reservation stay atomic in the replay-compatible context-bound Audit transaction. Project activity and mutation receipt inserts share the immutable insert/conflict helper but deliberately use a local Audit database transaction, not a potentially foreign context-bound transaction. Search limits and lookahead bounds are centralized; all scoped predicates and SQL argument order remain unchanged. Receipt get and search share a single column scanner and the search query builder only adds fixed parameterized filters. Rejection, replay and storage inspection retain their distinct persistence contracts. Storage inspection remains an independent read-only SQL transaction and retains its current table allowlist. No new database schemas or compatibility adapters are introduced.

## DTO and validation contracts

Endpoint wrappers, path parameters, body inputs, response shapes and internal mapping inputs have separate resource-owned files. Empty activity path/query placeholder files are removed. Public field names, types, JSON tags, path tags and response embedding stay intact. Nested request sections declare Valid and required strings use supported NotBlank rules. Service operation preparation executes the Core Process pipeline after authorization, with resource-owned error mapping and custom UUID, byte-length, timestamp, conditional and cross-field validation retained. Replay operator labels remain conditional on apply. Transport errors and domain validation errors are mapped at their own boundaries; no unsupported validation annotations or automatic normalization are introduced.

## Client boundaries

The public HTTP client groups project activity and receipt capabilities. All five HTTP methods use generated RequestLine implementations and the explicitly supplied handler; the destination retains its live workload authorization and REST validation. Producer publication is deliberately separate, uses generated Proxy methods, and preserves the original transaction context. Its service constructor binds every non-nil event store to the source selected by the trusted policy; nil stores remain detectable by the publication Prepare stage. The producer client constructor receives only the composed service, not a redundant policy. Resource constructors follow the same explicit naming pattern as Foundation, return their interfaces, and assert interface conformance against generated methods. No direct HTTP-to-service shortcut or generated-code edit is introduced.

## Shared validation and metadata

Occurrence and versioned envelope validation are exposed by the same EventValidator interface. Versioned payload validation and lossless JSON canonicalization run before activity construction; projection owns logical identity and semantic hashing. Event type, source, activity token and tenant identifier checks are shared. Publication and delivery verification reference the same canonical metadata keys. Monitoring and consumption share bounded outcomes from constants/delivery. Receipt transport and service errors share definitions; invalid receipt requests now use the canonical domain message rather than a second definition with the same code and status. Wire metadata, identity inputs and numeric limits are unchanged.

## Generic subject visibility

Occurrence subject-account selection belongs to the publishing service policy, just as typed projections explicitly supply their subject. Audit validates the optional subject UUID and includes it in the semantic digest; the logical event identity is unchanged. The producer clears caller-supplied subject data before invoking the owning policy, assigns the policy-selected subject, and rejects a conflicting supplied value. Publishers without a subject selector publish occurrences with no self-visible account. The Identity policy selects the account for its account occurrences; typed account and invitation projections already supply their subject. Self-search applies project, tenant and explicit subject-account predicates without interpreting asset types, and rejects a missing or invalid authenticated account identifier. Existing subject-account indexing supports this query. Since development data is disposable and occurrence semantic hashes change, regenerate affected development data rather than replaying pre-refactor occurrences as if their hashes were compatible. No historical migration or compatibility fallback is introduced.

## Dependency direction

Audit event decoding and delivery verification live in the event validator and process operation. Deterministic source identity is generated by the process helper from the existing namespace and canonical key; replay uses the same projection path. Event-to-Activity field mapping uses the existing Activity mapper. Projection consumes the generic Core event envelope and does not depend on producer implementation packages. Search validators depend on shared error definitions rather than the service layer, and services use those same sentinels directly. Receipt retrieval translates SQL absence into a repository-owned not-found error; service strategies map that error to the domain response without importing GORM. These changes do not alter route policies, visibility predicates or event identity.

## Phase 2 composition and generator boundaries

Replay service construction is shared by the public operator entry point and the command through a bootstrap-owned helper. Both use the supplied Audit database and source, with explicit repository and validator injection. Restricted repository construction is shared between runtime schema checks and restricted route registration, while route registration retains its independent schema checks, mux isolation and workload verifier.

Monitoring exposes a typed interface; its metrics, readiness and delivery implementations remain private. Common row collection and bounded-text checks are shared within their respective Audit layers. Concrete service strategies receive mapper interfaces rather than constructing generated mappers themselves.

The current mapper generator emits single-input struct mappings; slice and embedded response mappings must remain explicit. The current Searchable generator requires a two-parameter delegate and cannot express Audit’s explicit project, tenant and self-account scope. Do not use it by dropping these predicates or hiding scope in an unverified context. Repository, Service and Validator metadata do not replace explicit dependency composition. No generated output is committed.

## Phase 2 refinement conventions

Producer policy is owned by the internal producer DTO package and exposed as a public client alias. Internal service and strategy implementations consume the DTO directly. Schema checks are typed registrations executed in a fixed order; missing or nil required checks fail startup. Generated route registrations are selected through typed registration groups, retaining the protected and restricted mux boundaries.

Pagination limits remain constants; pagination validation belongs to a shared helper. Activity search field names are defined once under constants/data/fields and shared by cursor construction, validation and repository search configuration. The repository's search configuration remains explicit so project, tenant and subject predicates cannot be bypassed. DTO tags and annotation syntax keep their required literal forms.

Delivery verification compares canonical expected ownership metadata, including Infrastructure producer provenance, and rejects noncanonical casing. The Core empty and null helpers replace suitable raw checks without trimming strings or equating numeric zero or false with emptiness. Error comparisons, timestamp checks and numeric limits remain explicit. Occurrence and versioned publication helpers are separate; canonical JSON normalization stays within the event validator. Generated mapping methods continue to use explicit mapper-owned transformations, with timestamp normalization shared across resource mappers.

## Shared helper and constant ownership

Pagination helpers own bounded windows, offset and lookahead calculations and response trimming. Restricted searches verify the complete scoped result before trimming; empty restricted records remain JSON arrays, and activity/storage mappings preserve their existing nil semantics. Collection mapping composes the generated single-record mapper methods rather than duplicating iteration. The Audit process helper owns deterministic UUID derivation from the existing namespace and canonical key; event metadata and route parameter names remain in their respective constants packages. Producer strategies and event projection consume validator errors and token checks directly. Replay and storage use internal DTO types without intermediate service aliases; public replay types remain aliases at the service entry point. Resource validation error mapping is shared by transport and service validation where the same domain error is intended.

The generator review confirmed that @Searchable requires a two-argument concrete Search delegate and checks literal configuration keys. Audit keeps the scoped repository query explicit; annotations must never remove project, tenant or self-account restrictions. Slice response mapping and embedded destination structs remain unsupported by the current mapper generator, so only supported single-record mappings are generated.

## Replay and consumer boundaries

Replay receives the Core UnitOfWork contract from bootstrap, rather than importing GORM in the service or strategy. The unit of work retains the same Core transaction implementation and Replay still rejects an already active caller transaction. The Audit consumer exposes a Process interface, with concrete construction under impl; runtime and bootstrap share that contract. Receipt filters execute in a fixed order and remain parameterized. Occurrence string IDs and versioned nullable IDs use distinct shared validation helpers: an absent occurrence string and a nil pointer are permitted, but an explicitly supplied empty pointer is invalid.

## Operator strategy ownership

Audit's operator strategies consume the existing platform Command and Database contracts directly. The replay and storage packages own their typed execution callback contracts; construction belongs under impl, while helpers own argument parsing and command execution. The shared RunJSON helper applies the same timeout, exit-code handling, diagnostics and JSON encoding after successful flag parsing. Exact database-name checks, read-only storage inspection, replay dry-run defaults and explicit apply authorization remain unchanged.
