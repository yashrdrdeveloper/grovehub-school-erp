# Identity — Clean architecture (resource-first)

Identity is rebuilt to the same module topology as Foundation, Integration and Infrastructure. The exported root `main.go` exposes the common typed Bootstrap contract and explicit service client capabilities; dependency composition, routing, DTOs, entities and repositories are inside `internal/app`. All applied identity migration versions remain immutable and are embedded from `internal/resources/migrations`.

## Ownership

- Foundation owns Person and contacts; Identity stores an immutable PersonGID reference and does not modify Foundation tables directly.
- Identity owns accounts, tenant scope, username, credential hashes, session credentials, one-time proofs and queued invitation intent.
- Integration owns provider connections, Gmail/Outlook sends and OAuth credentials. Identity calls its public typed client from the registration delivery helper.
- Identity owns the `identity.account.changed.v1` producer; Infrastructure `EventStore.Enqueue` stores account events in the same local transaction as account creation, setup, updates, suspension and deactivation. Consumer deduplication remains required.
- The Account search operation shares `libs/core/search` request, query, cursor and field allowlisting conventions with Foundation, plus a resource-owned `AccountConfig`.

## Module SRP

`bootstrap/impl/{build,runtime,client,routes,repository,services,events,workers}.go` separates composition, HTTP registration and cancellable worker lifecycle. Identity controllers declare annotated HTTP verbs under the resource-specific access tiers; `routes/http.go` invokes generated registration groups only. Launcher owns tier classification and denies unauthorized external access. `controller/account/protected`, `controller/activation/public` and `controller/authentication/{public,protected}` adapt typed REST requests. `services/account`, `services/authentication`, `services/credential` and `services/registration` own business operations. `repository/<resource>/impl` owns SQL. `internal/resources/templates/registration/password_setup.html` owns presentation, while `registration/operations/register/helpers/mail.go` renders and sends through Integration.

## Security

Opaque session secrets are returned only in secure HttpOnly cookies for web traffic, never JSON. Identity provides a typed opaque access-token verifier to Launcher; the launcher gateway checks token hash, expiry, revocation and ACTIVE account through that verifier. The launcher also enforces trusted Origin and CSRF on stateful cookie operations. Public recovery exchanges consume emailed purpose-bound proofs, issue temporary grant cookies, and allow one-time password reset or setup. Password hashes use Argon2id. Sensitive changes require recent reauthentication.

Admin actions are restricted to the verified current account, explicit admin allowlist, and matching tenant ID; no admin account in the allowlist or no tenant assignment means fail closed. Tenant-foreign accounts are not disclosed. Initial controlled admin provisioning remains a deployment prerequisite.

## Operation ordering

Registration's `services/registration/operations/register` owns the account invitation creation flow. It is exposed by the `registration.Service.Register` interface and delegated to by Account.Create. The explicit chain is: authorize -> normalize -> idempotency -> Foundation person resolution -> persist tenant account and encrypted invitation in one Identity UnitOfWork. Foundation may have an independent transaction; compensate or reconcile partial remote writes rather than claiming cross-module ACID. Invitation delivery occurs after commit in an at-least-once worker, using the Integration action interface.

Authentication password login uses a narrow annotated `LoginStrategy` interface and `strategies/normal/operations/login/` implementation. A future OpenID Connect strategy has its own authorization-code / claims contract; it does not return null for inapplicable password-registration methods.\n\nThe backend annotation processor checks `@ChainOfResponsibility`, while the Create operation explicitly executes ordered stages with the shared `libs/core/pipeline/service.Run` runner. The annotation itself provides no authorization or transactional guarantee.

## Deployment and verification limitations

The initial Identity migration now refuses to overwrite an existing schema and does not delete migration history. Its Down rejects destructive rollback. Audit-journal retirement migrations lock and require empty legacy journals before dropping them; reconcile retained records with Audit and preserve an approved backup before proceeding. Apply only pending forward migrations using `identity_schema_state`. Historical Down operations may destroy data and are not supported deployment rollback procedures; use an approved backup or a new disposable development database. Existing version identifiers are retained; databases that already applied an older migration do not rerun it. Set `IDENTITY_ALLOWED_ORIGIN`, `IDENTITY_ADMIN_ACCOUNT_IDS`, `IDENTITY_INVITATION_KEY_B64`, `IDENTITY_SETUP_URL`, `IDENTITY_RESET_URL` using managed secrets/configuration. Password recovery is deliberately non-enumerating. Pending production release requirements include distributed rate limits (the local HTTP limiter is only per-instance), refresh-token replay family detection, admin bootstrap, tenant data backfill/rollback, end-to-end Integration sandbox sends and PostgreSQL-backed concurrency tests. Email-only login is enforced until a tenant-aware username-login contract is designed.

## Renamed entities

The Invitation entity is in `entity/invitation.go` and maps to `identity.invitations`; a forward Goose migration renames the existing invitation table without deleting queued emails. The shared one-time setup/reset credential entity remains `PasswordToken` in `entity/password_token.go`.

## Gateway limitations

The launcher supplies a verified Identity Principal to protected requests, plus an authorized tenant/PersonGID context to Integration. Restricted Gmail Pub/Sub push is verified through Integration's workload verifier. Unknown restricted calls are denied. Privileged internal gateway dispatch denies requests until a typed authorizer is configured; direct existing public service clients retain their own service invariants. OAuth sign-in for accounts is a future capability and is not represented as working by the strategy interface alone.

## Rate limit and operation contracts

Controller method `@RouteLimit N` metadata is validated by the shared generator and emitted as exact HTTP method+path policy. The `Identity` module's bootstrap returns generated rate limits to Launcher; no Identity route strings are maintained inside the generic limiter. Individual domain methods remain `services/authentication/operations/<action>` and `services/account/operations/<action>` contracts with `impl/` packages; `services/registration/registration.go` now defines separate `Service` (Register/Resend) and `InvitationSender` contracts; implementations live in `registration/impl` and `registration/operations/*`. `services/security/security.go` defines the access verifier interface. HTTP cookies are exposed as `transport/cookies.Manager` with `transport/cookies/impl` owned by the transport boundary.


## Refactor: composition, clients and activation

Identity's `@Client identityAccountClient` uses `@RequestLine` for GET account and POST account search, with a generated in-process HTTP client in `internal/app/client/account/impl`. The Runtime no longer delegates account methods to the service. `bootstrap/impl/bootstrap.go` composes dependencies, `runtime.go` manages lifecycle, and `bootstrap/helpers/workers.go` handles cancellation.

Protected account creation remains admin-only. Public `/identity/public/accounts/setup` and `/setup/status` routes belong to the activation controller and require a valid purpose-bound invitation setup grant. The offline administrator command is now `Platform `identity-bootstrap-admin` subcommand`, through the service-owned operator facade in `services/identity/internal/app/services/bootstrapadmin/operations/provision`.

## Dynamic Integration-managed mail routing

Identity owns invitation content, encrypted queue payload, tenant/account relationship and retry intent. Its worker resolves the tenant from the stored Identity account and calls Integration's `ExecuteSystemMail` instead of reading fixed tenant/connection environment IDs. Integration persists the chosen mail connection in `integration.system_mail_senders`, checks the active connection and `mail.send` capability, and accepts updates through admin-protected `POST /integrations/protected/connections/system-mail/sender` with body `{"connectionId":"<uuid>"}`. Configure a default sender per tenant before delivering invitations; a sender change requires no backend restart.

Startup now requires an Integration client and a valid 32-byte `IDENTITY_INVITATION_KEY_B64` secret. A disconnected or missing sender causes a delivery error rather than silently using a different account.

## Test resource layout

Service-owned test directories live under `internal/resources/tests/`, including unit and integration suites, helpers and mocks. Generated suites mirror the resource paths under `.generated/`.

## Bootstrap alignment (Batch 2)

Runtime requires one authoritative tenant-state resolver, initialized PostgreSQL, Foundation, Integration and Infrastructure event store. A bounded read-only check verifies core Identity tables before creating the Audit producer and starting workers. It does not certify column, index, constraint or receipt parity. Repository construction is centralized; shared mapper, invitation sender and event producer are reused in service/approval composition. Project catalog HTTP registration is isolated. Runtime retains cancellation, join and idempotent Close. The independent architecture workflow compiles maintained production packages (root, internal/app and required resources); stale integration support is tracked separately and must be repaired in the testing phase.

## Configuration and schema ownership (Batch 3)

Environment keys, strict RBAC mode and invitation key size are centralized in config/constants. config/helpers owns pure admin UUID parsing, key decoding, origin and HTTPS proof URL checks. Load stays usable for configuration parsing; runtime separately requires a 32-byte key and trusted HTTPS setup and reset links. This intentionally fails startup for missing or unsafe recovery links rather than discovering the misconfiguration while issuing proof. HTTP loopback development origins remain supported; malformed origins, credentials, query and fragment are rejected. The readiness check now belongs to repository/schema and includes all 21 identified live tables, including four durable receipt tables. It performs no runtime DDL and does not certify every column or constraint.

## Controller and private client boundary (Batch 4)

Account, public and protected authentication, activation, role, account-role, approval and capability controllers keep their resource/tier interfaces and constructors; individual handler implementations live in operation-specific files. Existing strict JSON decoding, error mapping, DTOs, rate-limit annotations, grant cookies and service authority checks are unchanged. The account client retains its existing restricted RequestLine paths. Its private mux registers only the restricted Get/Search read contract, using the same protected controller and guarded service. These private routes are not mounted on the external runtime mux; this is not a new workload API or an authorization bypass. The private client requires the same verified tenant context and live account permissions as browser reads. Project catalog/session restricted boundaries, transport constants and further validation/error cleanup remain separate work.


## Controller contract and restricted transport alignment (Batch 5)

The restricted-only generator maps protected routes to restricted paths. A second annotated private Account group collides with those paths, so private mux registration is now explicit, traced, and excluded from route discovery; client RequestLine annotations remain intact. Account and approval controllers use a single constructor with explicit dependencies and narrow read interfaces. The existing read-only test fixtures pass nil intentionally; production supplies all dependencies. Project catalog registration, activation, entitlement and provisioning share a typed restricted request runner. Exact path, method, workload ownership before body decoding, 64 KiB limit, no-store and status mappings are preserved. Session resolution uses shared HTTP constants and Core predicates; resend response has a typed DTO with unchanged JSON fields. No external route is added.

## DTO, entity and validation alignment (Batch 6)

Existing nested request validation tags now carry matching @Valid annotations. No new field validation is introduced at the transport boundary: authentication error precedence and recovery non-enumeration stay service-owned. AccountStatus, RoleStatus and TokenPurpose have dedicated entity files with unchanged names and values. The generated Account mapper keeps its local expression adapter and delegates role-list decoding to a pure helper. Account validator separates create, username and search implementations with named errors and limits. Account, Role and Approval search share existing limits without changing field operators, cursor or tenant predicates. Both existing search modes remain until their actual consumers and legacy role semantics are reviewed; removal is a subsequent scoped migration. Batch 5 route generation passed, but compilation failed on four unused cookie imports; these are removed here. Further search-field ownership, role mapping and annotation review remain open.

## Search fields and repository operation ownership (Batch 7)

A shared constants/searchfield registry owns Account, Role and Approval search wire keys. Resource validators, repository allowlists, and cursor hydration use those keys without expanding their allowed operators or tenant scope. Account search has one UUID-based primary-role normalization path, matching persisted account_roles; the unused historical persona-code search mode and alternate constructor are removed. Registration still rejects initial role assignment; the older standalone assignment helper remains pending its separate caller review. Approval summary/detail projections live in mappers/approval and are explicit because the existing generated Account mapper owns the single supported annotated mapper interface; detail authorization and intent verification remain in the service. Account repository implementation separates read, write, ownership, search and error handling while preserving the existing scoped projection and SQL. Existing integration callers of renamed validator constructors/search fields were aligned; integration execution remains deferred. Batch 6 independent generation and compilation passed (46739491632), formatting remains outstanding.

Project-catalog registration, activation, entitlement and provisioning are exposed through the restricted `ProjectCatalogController` interface and generated `@Routes` registration. The controller continues to verify owning workload before decoding bounded JSON, and the repository retains its independent ownership checks.
