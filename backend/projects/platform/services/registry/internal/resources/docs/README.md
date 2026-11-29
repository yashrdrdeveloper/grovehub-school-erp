# Platform Registry

Registry owns technical projects, tenants, workload identities, public keys and
explicit grants. Business records stay in consuming projects. Project codes and
tenant references are data, never compile-time business enumerations.

The first migration creates disabled-by-default projects, tenants and workloads,
with globally unique public keys, exact-scope grants and composite project/tenant
foreign keys. PostgreSQL 15 or newer is required. The CLI registers the migration
through the common bootstrap contract. Migrations seed provider-owned capabilities only, not projects or grants.

The public entry point is main.go. Annotated entities mirror all six tables.
Project and tenant read services require exact verified scope and capability;
they do not authenticate credentials themselves. Repositories are internal.

Provisioning writes, key/grant lifecycle, live credential verification and
annotation-owned restricted route composition are implemented. Registry can
now be explicitly mounted by the launcher; migration of other services to
Registry-backed authorization remains separate.

Project creation requires a platform capability; tenant creation requires a
project capability. Both start disabled. Lifecycle writes require an explicit
resource scope and expected version, and reject stale or no-op transitions.
Disabling a tenant increments its session generation; disabling a project
atomically increments every existing tenant generation. Tenant activation
locks the project and requires it to be active. The launcher checks live project and tenant state through Registry for its configured session project.

Workload provisioning is deliberately platform-scoped. Registering a workload
does not grant any capabilities. Only canonical Ed25519 public keys are
accepted, with bounded validity. Rotation is add-new then revoke-old, allowing
a controlled overlap; revoked key identifiers and public keys cannot be reused.
Grant creation requires a provider-owned capability and an exact target scope.
Grant revocation deletes the grant. Lifecycle writes require expected versions.
The launcher requires the Registry runtime and an explicit deployment audience.

Live verification is available through Bootstrap().Build(Dependencies) and
Runtime.Authorization(). The route provider must supply an exact target,
capability, method and request URI. The signed credential binds those values
and a deployment-specific audience. The resolver reads active key, caller,
grant and target state in one database statement; no stale-key cache or
legacy fallback is used. The inactive-target exception must be restricted
to provider-defined lifecycle/recovery routes, not request parameters.

The initial verifier accepts workload-only credentials, never actor or
session assertions. Delegation will require independently verified identity
proof. Credentials are short-lived bearer tokens, not single-use nonces;
mutation replay still requires idempotency/expected-version checks. Since
the existing token timestamp has second precision, sign after the next
whole second following key activation or workload status change. Registry
controllers use this verifier directly; other gateway routes are unchanged.

## First administrator

After applying Registry migrations, invoke the service-owned operator command
through the common Platform CLI:

```text
registry-bootstrap-admin --issuer operator --subject initial-administrator \
  --key-id operator-key --public-key <base64url-ed25519-public-key> \
  --valid-from <RFC3339> --valid-until <RFC3339>
```

Supply the public key only. The command takes a database-owned lock, checks that
no workloads exist and creates an active platform workload, its key and eight
explicit platform capabilities in one transaction. It fails on a second
invocation. It does not seed project or tenant grants, accept private keys or
expose any HTTP bootstrap endpoint. Recovery or rotation after initialization
must use authorized operations or a separately reviewed offline recovery process.

## Restricted routes

The runtime exposes RegisterHTTP. Route declarations remain in the resource
controller interfaces; internal/app/routes/http.go calls the generated
registrations. Run the repository annotation generation script before building.

The thirteen operations are restricted to the Registry prefix. Each controller
verifies the route-owned capability and exact target before decoding request
data. Public/protected aliases are not permitted.

Set PLATFORM_REGISTRY_AUDIENCE to a nonempty, deployment-specific value after
applying Registry migrations and provisioning the initial administrator.
Clients must sign credentials for that exact audience. Without an audience, Platform startup fails. The launcher dispatches only matching
registered restricted routes to the service-owned authorization handlers;
requests carrying browser cookies or identity proofs are rejected. Other
services still use their existing gateway policies. The full build and
PostgreSQL-backed integration suite must pass before enabling these routes.

## Typed clients

The provider owns the public contracts under client/project, client/tenant
and client/workload. Their thirteen methods use @Client and @RequestLine.
The generated implementations live in the service-local annotation overlay;
the handwritten receiver and constructor remain under internal/app/client.
Registry returns the standard GrooveHub success/error envelope (204 has no
body), not raw JSON, so the generated clients can decode it.

Construct clients with registry.NewProjectClient, NewTenantClient or
NewWorkloadClient, providing an explicit authenticated HTTP handler.
For in-process calls, authorization.AuthenticatedHandler wraps the trusted
destination and calls a caller-owned TokenSource for the exact outgoing method
and URI. The caller must sign with its own workload key, deployment audience,
capability and exact project/tenant target. Browser credentials are not
forwarded. Registry still verifies every request against live database state.
Do not manufacture a trusted execution context or bypass controllers.

The generated client calls use the same handler contract for local and remote
execution. Independent projects can construct a network handler with
`authorization.NewRemoteHandler(authorization.RemoteConfig{...})` and pass it
to `registry.NewProjectClient`, `NewTenantClient` or `NewWorkloadClient`.
Supply the Platform origin, deployment audience, issuer, subject, key ID and
caller-owned Ed25519 private key. The origin must use HTTPS (HTTP is permitted
only on numeric loopback addresses). The generic Core gateway transport pins
the origin, rejects redirects, limits response size, and strips browser
credentials. Registry's outbound policy derives exactly one capability and
target from the method and canonical route parameters, not request headers.
Unknown operations, invalid identifiers and query strings are rejected before
network dispatch. Remote calls do not imply a shared transaction or a trusted
execution context; the destination checks all live grants independently.
There are no application-level automatic retries. The calling workload must
handle uncertain mutation outcomes and key rotation. The remote policies must
remain synchronized with annotated controller routes; tests exercise all
thirteen current operations.

## Registry-backed session ownership

Set PLATFORM_SESSION_PROJECT_ID to the UUID of an existing Registry project
and PLATFORM_REGISTRY_AUDIENCE to the deployment audience. This configures mandatory
live Registry tenant state for existing Identity and Integration
session consumers. Registry must be migrated and the project and tenant records
provisioned before their sessions can be accepted.

The legacy session contract supplies only a tenant ID. The launcher binds it
to the explicitly configured project, never to a header or a guessed project.
Requests are denied on missing ownership, inactive targets, database errors
or invalid session generation. There is no School access-check client or fallback.

New code can use session.ProjectTenantStateLookup, LookupScopedTenant and
CheckScopedTenantSession with the complete scope.Target. These APIs do not
authorize resource actions; the action still requires verified execution
scope and capability. The current bound-project adapter is a migration step,
not a multi-project account or session schema. Legacy school-specific gateway
workload strategies are unchanged until their consumers are migrated.

## Generic provider authorization

Providers may depend on the narrow authorization.Verifier interface instead
of a Registry runtime or a concrete workload subject. authorization.HTTPPolicy
describes an exact target, capability and optional inactive-target exception;
authorization.AuthorizeHTTP verifies the signed credential independently on
every request. All existing Registry controllers use this common verifier.

For new workload-only routes, authorization.Protect wraps the service-owned
handler after ServeMux has matched its method and bound its path parameters.
A RoutePolicy derives project and tenant ownership from those parameters
(or an explicitly configured fixed project for transitional providers).
It rejects implicit HEAD, unclassified/public/protected routes, browser
cookies, identity proofs, missing/ambiguous credentials, invalid ownership
and mismatched verified contexts. There is no legacy authorization fallback
within this middleware. The provider must declare the capability in Registry
and enforce resource ownership in its services and repositories; the
middleware does not make tenant-only storage multi-project safe. Providers
must also set their own request deadlines and body limits.

Delegated actor operations require independently verified identity and
session ownership, and must not be migrated by treating a workload as a user.
The existing school-specific Audit receipts, Identity delegation and gateway
strategies remain until their provider contracts and project callers are
replaced. No legacy route has been switched to the new middleware in this step.

## Independent consumer contract

The service-owned OpenAPI specification at `internal/resources/api/openapi/v1/openapi.yaml` defines all thirteen restricted operations, including standard success envelopes and explicit scope requirements. The contract bundle exports this specification; School generates `internal/generated/registry` and Internal Tool generates `internal/generated/platformregistry`, distinct from its School business-directory SDK. Generating a client does not grant authorization. Callers must sign the exact request URI, method, audience, capability and target; the generated bearer configuration alone does not implement signing. No runtime provisioning or lifecycle orchestration is implied by SDK generation.

## Retry-safe tenant provisioning

POST /registry/restricted/projects/{projectId}/tenants ensures a single tenant per immutable project/externalReference pair. A newly inserted tenant starts DISABLED with version and generation 1. An identical reference submitted by an authorized project-level creator returns the existing tenant's current state (201), including after status transitions; it never resets access or generation. Different projects may use the same reference independently. No tenant-level grant or activation is inferred from the create grant. The unique constraint and conflict-targeted insert prevent duplicates; callers may explicitly repeat the same reference after an uncertain response, but must not treat an existing ACTIVE tenant as newly provisioned.
