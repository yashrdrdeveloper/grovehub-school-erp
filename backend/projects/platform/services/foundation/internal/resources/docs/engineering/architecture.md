# Foundation — Implementation Architecture

**Owner:** Person identity aggregate and contact associations.

## Public contract and bootstrap

```text
services/foundation/
├── main.go                                 # typed Bootstrap
├── client/person/person.go                 # @Client, typed public DTO aliases
├── client/person/constants/error.go        # client-visible error aliases
└── internal/
    ├── app/
    │   ├── bootstrap/{bootstrap.go,dependencies.go,constants/,contracts/,helpers/,impl/}
    │   ├── dto/person/{operations,params,request,response}.go
    │   ├── entity/{person,person_status,contact,contact_type,contact_identity}.go
    │   ├── constants/{capability,error,events,searchfield}/
    │   ├── validators/person/
    │   ├── mappers/person/
    │   ├── repository/{person,contact}/
    │   ├── services/person/{impl,operations,helpers}/
    │   ├── controller/person/restricted/
    │   ├── routes/http.go
    │   └── events/{auditpolicy,producers/person}/
    └── resources/{resources.go,migrations/,api/openapi/v1/,docs/,tests/}
```

`foundation.Bootstrap().Build(foundation.Dependencies{Logger: logger, DB: db, Events: eventStore})` composes the typed public client, request validation, Person and Contact repositories, the Person service operations and the event producer. `foundation.Bootstrap().Migration().Run(ctx, db)` applies only the embedded Foundation schema migrations. Generated annotated methods and routes live under an ignored service `.generated/` overlay rather than the maintained source tree.

## Person aggregate and SRP

- `entity/person.go`: UUIDv7 `gid`, lifecycle status, version, normalized search projection, idempotency identity and timestamps.
- `entity/contact.go`: separate persisted contacts with type (email/phone), normalized value, primary/verified flags, timestamps and association to Person GID.
- `repository/person/`: operation-specific create/read/update implementations, idempotency lookup and safe generated search. `@Searchable` uses resource-owned configuration with generator-required literal keys and cursor expressions.
- `repository/contact/`: contact batch retrieval/persistence. No independent contact business lifecycle.
- `validators/person/`: operation-specific rules, validation limits, name/contact normalization, PATCH presence, search field/operator rules. No SQL.
- `mappers/person/`: entity-to-response and request-to-command representation changes.
- `services/person/impl/`: wires operation implementations, not the algorithms themselves.
- `services/person/operations/`: `create`, `getbygid`, `update`, `search`, `deactivate`. Multistep operations own flows/strategies; simple reads avoid artificial chains.
- `controller/person/restricted/`: generated route contract and actual request/response adapter.
- `events/producers/person/`: changed event type, pipeline and transaction-bound store; transport delivery stays in Infrastructure.
- `events/auditpolicy/`: internal publication policy with a private validation callback. Only bootstrap constructs the Audit client; no public Foundation Audit policy package is needed.

## Validation ownership

Both registered restricted routes and the trusted in-process Person client enter the same controller pipeline. Create and Update run annotation normalization, resource normalization, DTO tag validation and resource validation once before invoking the internal service. Update reuses that canonical PATCH in its mutation and conflict reconciliation rather than normalizing again. The internal mutation service is not an entrypoint for raw external requests. Search performs transport DTO checks in the controller, then builds its normalized typed query and cursor once in the service Prepare stage through the injected PersonValidator. Invalid search never reaches the repository. Get and Deactivate retain canonical UUIDv7 checks at aggregate reads.

## Atomicity and conflicts

The Create, Update and Deactivate flows operate through shared PostgreSQL transaction scope when writing associated rows, idempotency state and the outbox event. Contact normalized values and primary flags must not violate the aggregate's constraints. Requests returning the same idempotent result must not emit another event. Version predicates protect updates; a conflict is reported with a stable error, not an unseen overwrite.

PATCH has three states for optional fields (omitted, explicit null, value). Replacing contact collections is a whole-set decision, not implicit merge. Verified status is Foundation-managed, not supplied by arbitrary clients.

## External boundaries

Persons and normalized contacts are intentionally platform-global identity records, not tenant-owned profiles. The registered `/foundation/restricted/persons` HTTP routes require an authenticated platform workload execution with the exact operation capability. Tenant and project grants cannot authorize global person searches or mutations. Sibling modules use the trusted in-process `client/person` contract; project-facing APIs must independently enforce membership and authorization before calling it. Do not expose that client mux as a public listener.

## Migrations and deployment

Embeds `internal/resources/migrations/000001_create_foundation_schema.sql`. Infrastructure owns the live messaging table. Apply service migrations in dependency order. The initial migration creates the schema without dropping existing data. Rollback refuses to destroy identity history; use a fresh disposable development database rather than resetting Foundation. Existing databases with inconsistent migration state must be reconciled explicitly. Runtime performs bounded read-only Person and Contact table/column checks before composing the service; these are not a full constraint/index audit and runtime never applies migrations. Repository construction, service composition, controller construction and the private client mux have distinct bootstrap files. Infrastructure owns all event delivery.

## Architecture verification

The independent `Foundation architecture` workflow verifies tracked Go formatting, annotation generation and compilation of the Foundation service using the generated overlay. It does not establish unit-test coverage, PostgreSQL integration correctness or full platform compatibility. Core predicates (`IsEmpty`, `IsNotEmpty`, `IsNull`, `IsNotNull`, `IsEqual`, `IsNotEqual`) are used for domain checks; Go error handling and generator-required literals remain unchanged.

## Tests

Tests mirror app ownership under `internal/resources/tests/unit-test` for controllers, event producer/pipeline, operations, helpers and generated client/route constraints. PostgreSQL integration tests should cover contact uniqueness, transaction rollback, optimistic version and outbox atomicity; a mock alone does not establish these guarantees.

## Restricted controller composition

The annotated Person controller lives under `controller/person/restricted/`. Each operation owns its typed REST configuration. Shared request helpers enforce a one-MiB JSON body limit and strict decoding/query binding; PATCH custom decoder behavior remains governed by its generated DTO. The external wrapper verifies the platform workload and exact capability before DTO processing, adds no-store, and retains a bare 403 for denied requests. The private client mux still registers the business controller directly; callers are responsible for trusted authorization. The public client uses the same five restricted URLs, not a compatibility route.
