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
annotation-owned restricted route composition are implemented. Launcher and
gateway cutover are separate integration steps.

Project creation requires a platform capability; tenant creation requires a
project capability. Both start disabled. Lifecycle writes require an explicit
resource scope and expected version, and reject stale or no-op transitions.
Disabling a tenant increments its session generation; disabling a project
atomically increments every existing tenant generation. Tenant activation
locks the project and requires it to be active. The gateway must still check
live project and tenant state when it is cut over.

Workload provisioning is deliberately platform-scoped. Registering a workload
does not grant any capabilities. Only canonical Ed25519 public keys are
accepted, with bounded validity. Rotation is add-new then revoke-old, allowing
a controlled overlap; revoked key identifiers and public keys cannot be reused.
Grant creation requires a provider-owned capability and an exact target scope.
Grant revocation deletes the grant. Lifecycle writes require expected versions.
The runtime can register restricted HTTP routes explicitly. The launcher must
not mount them until its gateway integration is ready.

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
data. The launcher is not yet wired to mount this runtime. Public/protected
aliases are not permitted.
